package handlers

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/AlexTsandas/Trialog/Backend/config"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type oauthProvider struct {
	key   string
	label string
}

var (
	googleProvider = oauthProvider{key: "google", label: "Google"}
	githubProvider = oauthProvider{key: "github", label: "GitHub"}
)

func finishGoogleSignIn(c *gin.Context, idToken *oidc.IDToken) {
	finishOAuthSignIn(c, googleProvider, idToken.Subject, func() (string, error) {
		var claims struct {
			Email         string `json:"email"`
			EmailVerified bool   `json:"email_verified"`
		}
		if err := idToken.Claims(&claims); err != nil || !claims.EmailVerified {
			return "", nil
		}
		return claims.Email, nil
	})
}

func CompleteGoogleSignUp(c *gin.Context) {
	completeOAuthSignUp(c, googleProvider)
}

func finishOAuthSignIn(c *gin.Context, provider oauthProvider, subject string, signupEmail func() (string, error)) {
	ctx := c.Request.Context()
	userID, err := findOAuthUser(ctx, config.DB.QueryRow, provider, subject)
	newAccount := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !newAccount {
		oauthAccountError(c, provider)
		return
	}

	var email string
	if newAccount {
		email, err = signupEmail()
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "Could not read your " + provider.label + " email"})
			return
		}
		if email == "" || utf8.RuneCountInString(email) > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "A verified " + provider.label + " email is required"})
			return
		}
	}

	tx, err := config.DB.Begin(ctx)
	if err != nil {
		oauthAccountError(c, provider)
		return
	}
	defer tx.Rollback(ctx)

	if !newAccount {
		commitOAuthSession(c, tx, provider, userID)
		return
	}

	// Another request may have completed signup during the email lookup.
	userID, err = findOAuthUser(ctx, tx.QueryRow, provider, subject)
	if err == nil {
		commitOAuthSession(c, tx, provider, userID)
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		oauthAccountError(c, provider)
		return
	}

	var emailTaken bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM users WHERE lower(email) = lower($1))`, email,
	).Scan(&emailTaken)
	if err != nil {
		oauthAccountError(c, provider)
		return
	}
	if emailTaken {
		c.JSON(http.StatusConflict, gin.H{"error": "Use your existing Trialog sign-in method"})
		return
	}

	pendingToken := rand.Text()
	_, err = tx.Exec(ctx, `
		INSERT INTO pending_oauth_signups
		    (token_hash, provider, provider_user_id, email, expires_at)
		VALUES ($1, $2, $3, $4, NOW() + INTERVAL '10 minutes')
		ON CONFLICT (provider, provider_user_id) DO UPDATE
		SET token_hash = EXCLUDED.token_hash,
		    email = EXCLUDED.email,
		    expires_at = EXCLUDED.expires_at`,
		hashRefreshToken(pendingToken), provider.key, subject, email,
	)
	if err != nil {
		oauthAccountError(c, provider)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		oauthAccountError(c, provider)
		return
	}

	setOAuthSignupCookie(c, provider, pendingToken, 600)
	c.JSON(http.StatusOK, gin.H{"next": "choose_username"})
}

func completeOAuthSignUp(c *gin.Context, provider oauthProvider) {
	c.Header("Cache-Control", "no-store")

	restartError := gin.H{"error": "Start " + provider.label + " sign-in again"}
	pendingToken, err := c.Cookie(provider.key + "_signup")
	if err != nil || pendingToken == "" {
		c.JSON(http.StatusUnauthorized, restartError)
		return
	}

	var input struct {
		Username string `json:"username"`
	}
	if c.ContentType() != "application/json" || c.ShouldBindJSON(&input) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Send your username as JSON"})
		return
	}

	ctx := c.Request.Context()
	tx, err := config.DB.Begin(ctx)
	if err != nil {
		oauthAccountError(c, provider)
		return
	}
	defer tx.Rollback(ctx)

	tokenHash := hashRefreshToken(pendingToken)
	var subject, email string
	err = tx.QueryRow(ctx, `
		SELECT provider_user_id, email
		FROM pending_oauth_signups
		WHERE token_hash = $1 AND provider = $2 AND expires_at > NOW()
		FOR UPDATE`, tokenHash, provider.key,
	).Scan(&subject, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusUnauthorized, restartError)
		return
	}
	if err != nil {
		oauthAccountError(c, provider)
		return
	}

	userID, err := findOAuthUser(ctx, tx.QueryRow, provider, subject)
	if errors.Is(err, pgx.ErrNoRows) {
		username := strings.TrimSpace(input.Username)
		if username == "" || utf8.RuneCountInString(username) > 50 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Choose a username up to 50 characters"})
			return
		}

		err = tx.QueryRow(ctx, `
			WITH new_user AS (
				INSERT INTO users (username, email)
				VALUES ($1, $2)
				ON CONFLICT DO NOTHING
				RETURNING id
			)
			INSERT INTO auth_identities (provider, provider_user_id, user_id)
			SELECT $3, $4, id FROM new_user
			RETURNING user_id`, username, email, provider.key, subject,
		).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusConflict, gin.H{"error": "That username or email is already in use"})
			return
		}
	}
	if err != nil {
		oauthAccountError(c, provider)
		return
	}

	if _, err := tx.Exec(ctx, `DELETE FROM pending_oauth_signups WHERE token_hash = $1`, tokenHash); err != nil {
		oauthAccountError(c, provider)
		return
	}

	commitOAuthSession(c, tx, provider, userID)
}

func findOAuthUser(
	ctx context.Context,
	queryRow func(context.Context, string, ...any) pgx.Row,
	provider oauthProvider,
	subject string,
) (int, error) {
	var userID int
	err := queryRow(ctx, `
		SELECT user_id FROM auth_identities
		WHERE provider = $1 AND provider_user_id = $2`, provider.key, subject,
	).Scan(&userID)
	return userID, err
}

func commitOAuthSession(c *gin.Context, tx pgx.Tx, provider oauthProvider, userID int) {
	ctx := c.Request.Context()
	refreshToken := rand.Text()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	if _, err := tx.Exec(ctx, `
		INSERT INTO sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1, $2, $3)`, userID, hashRefreshToken(refreshToken), expiresAt,
	); err != nil {
		oauthAccountError(c, provider)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		oauthAccountError(c, provider)
		return
	}

	setOAuthSignupCookie(c, provider, "", -1)
	setRefreshCookie(c, refreshToken, expiresAt)
	c.JSON(http.StatusOK, gin.H{"status": "signed_in"})
}

func setOAuthSignupCookie(c *gin.Context, provider oauthProvider, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     provider.key + "_signup",
		Value:    value,
		Path:     "/auth/" + provider.key + "/complete",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   os.Getenv("ENV") == "production",
		SameSite: http.SameSiteStrictMode,
	})
}

func oauthAccountError(c *gin.Context, provider oauthProvider) {
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not finish " + provider.label + " sign-in"})
}
