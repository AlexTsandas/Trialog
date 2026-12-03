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

const googleSignupCookie = "google_signup"

func finishGoogleSignIn(c *gin.Context, idToken *oidc.IDToken) {
	ctx := c.Request.Context()
	tx, err := config.DB.Begin(ctx)
	if err != nil {
		googleAccountError(c)
		return
	}
	defer tx.Rollback(ctx)

	userID, err := findGoogleUser(ctx, tx, idToken.Subject)
	if err == nil {
		commitGoogleSession(c, tx, userID)
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		googleAccountError(c)
		return
	}

	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := idToken.Claims(&claims); err != nil ||
		!claims.EmailVerified || claims.Email == "" || utf8.RuneCountInString(claims.Email) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "A verified Google email is required"})
		return
	}

	var emailTaken bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE lower(email) = lower($1))`,
		claims.Email,
	).Scan(&emailTaken)
	if err != nil {
		googleAccountError(c)
		return
	}
	if emailTaken {
		c.JSON(http.StatusConflict, gin.H{"error": "Use your existing Trialog sign-in method"})
		return
	}

	pendingToken := rand.Text()
	_, err = tx.Exec(ctx, `
		INSERT INTO pending_oauth_signups (token_hash, provider, provider_user_id, email, expires_at)
		VALUES ($1, 'google', $2, $3, NOW() + INTERVAL '10 minutes')
		ON CONFLICT (provider, provider_user_id) DO UPDATE
		SET token_hash = EXCLUDED.token_hash,
		    email = EXCLUDED.email,
		    expires_at = EXCLUDED.expires_at`,
		hashRefreshToken(pendingToken), idToken.Subject, claims.Email,
	)
	if err != nil {
		googleAccountError(c)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		googleAccountError(c)
		return
	}

	setGoogleSignupCookie(c, pendingToken, 600)
	c.JSON(http.StatusOK, gin.H{"next": "choose_username"})
}

func CompleteGoogleSignUp(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	pendingToken, err := c.Cookie(googleSignupCookie)
	if err != nil || pendingToken == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Start Google sign-in again"})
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
		googleAccountError(c)
		return
	}
	defer tx.Rollback(ctx)

	tokenHash := hashRefreshToken(pendingToken)
	var subject, email string
	err = tx.QueryRow(ctx, `
		SELECT provider_user_id, email
		FROM pending_oauth_signups
		WHERE token_hash = $1 AND provider = 'google' AND expires_at > NOW()
		FOR UPDATE`, tokenHash,
	).Scan(&subject, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Start Google sign-in again"})
		return
	}
	if err != nil {
		googleAccountError(c)
		return
	}

	userID, err := findGoogleUser(ctx, tx, subject)
	if errors.Is(err, pgx.ErrNoRows) {
		username := strings.TrimSpace(input.Username)
		if username == "" || utf8.RuneCountInString(username) > 50 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Choose a username up to 50 characters"})
			return
		}

		// Create the user and link the Google identity together.
		err = tx.QueryRow(ctx, `
			WITH new_user AS (
				INSERT INTO users (username, email)
				VALUES ($1, $2)
				ON CONFLICT DO NOTHING
				RETURNING id
			)
			INSERT INTO auth_identities (provider, provider_user_id, user_id)
			SELECT 'google', $3, id FROM new_user
			RETURNING user_id`, username, email, subject,
		).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusConflict, gin.H{"error": "That username or email is already in use"})
			return
		}
	}
	if err != nil {
		googleAccountError(c)
		return
	}

	if _, err := tx.Exec(ctx, `DELETE FROM pending_oauth_signups WHERE token_hash = $1`, tokenHash); err != nil {
		googleAccountError(c)
		return
	}
	commitGoogleSession(c, tx, userID)
}

func findGoogleUser(ctx context.Context, tx pgx.Tx, subject string) (int, error) {
	var userID int
	err := tx.QueryRow(ctx, `
		SELECT user_id FROM auth_identities
		WHERE provider = 'google' AND provider_user_id = $1`, subject,
	).Scan(&userID)
	return userID, err
}

func commitGoogleSession(c *gin.Context, tx pgx.Tx, userID int) {
	ctx := c.Request.Context()
	refreshToken := rand.Text()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	if _, err := tx.Exec(ctx, `
		INSERT INTO sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1, $2, $3)`, userID, hashRefreshToken(refreshToken), expiresAt); err != nil {
		googleAccountError(c)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		googleAccountError(c)
		return
	}

	setGoogleSignupCookie(c, "", -1)
	setRefreshCookie(c, refreshToken, expiresAt)
	c.JSON(http.StatusOK, gin.H{"status": "signed_in"})
}

func setGoogleSignupCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     googleSignupCookie,
		Value:    value,
		Path:     "/auth/google/complete",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   os.Getenv("ENV") == "production",
		SameSite: http.SameSiteStrictMode,
	})
}

func googleAccountError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not finish Google sign-in"})
}
