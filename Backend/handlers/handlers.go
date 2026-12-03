package handlers

import (
	"context"
	"crypto/rand"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/AlexTsandas/Trialog/Backend/config"
	"github.com/AlexTsandas/Trialog/Backend/services"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func GetTest(c *gin.Context) {

	message := "Hello, World!"
	c.JSON(http.StatusOK, gin.H{
		"message": message,
	})
}

type signupRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func SignUp(c *gin.Context) {
	var input signupRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid signup input"})
		return
	}

	if len(input.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password exceeds 72 bytes"})
		return
	}

	code, err := services.GenerateVerificationCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate verification code"})
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not hash password"})
		return
	}

	codeHash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not hash verification code"})
		return
	}

	ctx := c.Request.Context()

	// Free the username or email if an earlier signup expired.
	_, err = config.DB.Exec(ctx,
		`DELETE FROM pending_signups
		 WHERE expires_at <= CURRENT_TIMESTAMP
		   AND (username = $1 OR email = $2)`,
		input.Username, input.Email,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not prepare signup"})
		return
	}

	var pendingID int
	err = config.DB.QueryRow(ctx,
		`INSERT INTO pending_signups (username, email, password_hash, code_hash, expires_at)
		 SELECT $1::varchar, $2::varchar, $3::varchar, $4::text, CURRENT_TIMESTAMP + INTERVAL '10 minutes'
		 WHERE NOT EXISTS (
		     SELECT 1 FROM users WHERE username = $1 OR email = $2
		 )
		 ON CONFLICT DO NOTHING
		 RETURNING id`,
		input.Username, input.Email, string(passwordHash), string(codeHash),
	).Scan(&pendingID)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusConflict, gin.H{"error": "That username or email is already in use"})
		return
	}
	if err != nil {
		log.Printf("insert pending signup failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save pending signup"})
		return
	}

	if err := services.SendEmail(input.Email, code); err != nil {
		// Give cleanup time to finish even if the client disconnected.
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()

		if _, err := config.DB.Exec(cleanupCtx,
			`DELETE FROM pending_signups WHERE id = $1`, pendingID,
		); err != nil {
			log.Printf("could not delete pending signup %d after email delivery failed", pendingID)
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not send verification email"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Verification email sent"})
}

func VerifyEmail(c *gin.Context) {
	const maxAttempts = 3

	var input struct {
		Email string `json:"email" binding:"required,email"`
		Code  string `json:"code" binding:"required,len=6,number"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Enter a valid email and six-digit code"})
		return
	}

	ctx := c.Request.Context()
	internalError := func() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not verify email"})
	}

	tx, err := config.DB.Begin(ctx)
	if err != nil {
		internalError()
		return
	}
	defer tx.Rollback(ctx)

	var pendingID, attempts int
	var username, passwordHash, codeHash string
	var expiresAt time.Time

	// Keep this signup locked until we save the attempt or finish verification.
	err = tx.QueryRow(ctx,
		`SELECT id, username, password_hash, code_hash, expires_at, attempts
		 FROM pending_signups
		 WHERE email = $1
		 FOR UPDATE`,
		input.Email,
	).Scan(&pendingID, &username, &passwordHash, &codeHash, &expiresAt, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusGone, gin.H{
			"error":          "This signup is no longer pending",
			"restart_signup": true,
		})
		return
	}
	if err != nil {
		internalError()
		return
	}

	deletePendingAndCommit := func() bool {
		if _, err := tx.Exec(ctx,
			`DELETE FROM pending_signups WHERE id = $1`, pendingID,
		); err != nil {
			internalError()
			return false
		}
		if err := tx.Commit(ctx); err != nil {
			internalError()
			return false
		}
		return true
	}

	if !time.Now().Before(expiresAt) || attempts >= maxAttempts {
		if deletePendingAndCommit() {
			c.JSON(http.StatusGone, gin.H{
				"error":          "This verification code is no longer valid",
				"restart_signup": true,
			})
		}
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(codeHash), []byte(input.Code))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		attempts++

		if attempts >= maxAttempts {
			if deletePendingAndCommit() {
				c.JSON(http.StatusGone, gin.H{
					"error":          "Too many incorrect codes. Sign up again",
					"restart_signup": true,
				})
			}
			return
		}

		if _, err := tx.Exec(ctx,
			`UPDATE pending_signups SET attempts = $1 WHERE id = $2`,
			attempts, pendingID,
		); err != nil {
			internalError()
			return
		}
		if err := tx.Commit(ctx); err != nil {
			internalError()
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error":              "Incorrect verification code",
			"attempts_remaining": maxAttempts - attempts,
		})
		return
	}
	if err != nil {
		internalError()
		return
	}

	var userID int
	err = tx.QueryRow(ctx,
		`INSERT INTO users (username, email, password_hash)
		 VALUES ($1, $2, $3)
		 ON CONFLICT DO NOTHING
		 RETURNING id`,
		username, input.Email, passwordHash,
	).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		if deletePendingAndCommit() {
			c.JSON(http.StatusConflict, gin.H{
				"error":          "That username or email is already in use",
				"restart_signup": true,
			})
		}
		return
	}
	if err != nil {
		internalError()
		return
	}

	accessToken, err := createAccessToken(userID)
	if err != nil {
		internalError()
		return
	}

	refreshToken := rand.Text()
	sessionExpiresAt := time.Now().Add(7 * 24 * time.Hour)

	if _, err := tx.Exec(ctx,
		`INSERT INTO sessions (user_id, refresh_token_hash, expires_at)
		 VALUES ($1, $2, $3)`,
		userID, hashRefreshToken(refreshToken), sessionExpiresAt,
	); err != nil {
		internalError()
		return
	}

	// Save the account, session, and pending-row deletion together.
	if !deletePendingAndCommit() {
		return
	}

	setRefreshCookie(c, refreshToken, sessionExpiresAt)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusCreated, gin.H{"access_token": accessToken})
}

type signInRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func SignIn(c *gin.Context) {
	var input signInRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid sign-in input"})
		return
	}

	var userID int
	var storedHash string

	err := config.DB.QueryRow(
		c.Request.Context(),
		`SELECT id, password_hash FROM users WHERE email = $1 AND password_hash IS NOT NULL`,
		input.Email,
	).Scan(&userID, &storedHash)

	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not sign in"})
		return
	}

	if len(input.Password) > 72 ||
		bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(input.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	accessToken, err := createAccessToken(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create access token"})
		return
	}

	refreshToken := rand.Text()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	_, err = config.DB.Exec(
		c.Request.Context(),
		`INSERT INTO sessions (user_id, refresh_token_hash, expires_at)
     VALUES ($1, $2, $3)`,
		userID,
		hashRefreshToken(refreshToken),
		expiresAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create session"})
		return
	}

	setRefreshCookie(c, refreshToken, expiresAt)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}

func Refresh(c *gin.Context) {
	oldToken, err := c.Cookie("refresh_token")
	if err != nil || oldToken == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Please sign in again"})
		return
	}

	newToken := rand.Text()
	ctx := c.Request.Context()

	tx, err := config.DB.Begin(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not refresh session"})
		return
	}
	defer tx.Rollback(ctx)

	var userID int
	var expiresAt time.Time

	err = tx.QueryRow(
		ctx,
		`UPDATE sessions
         SET refresh_token_hash = $1
         WHERE refresh_token_hash = $2
           AND expires_at > CURRENT_TIMESTAMP
           AND revoked_at IS NULL
         RETURNING user_id, expires_at`,
		hashRefreshToken(newToken),
		hashRefreshToken(oldToken),
	).Scan(&userID, &expiresAt)

	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Please sign in again"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not refresh session"})
		return
	}

	accessToken, err := createAccessToken(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create access token"})
		return
	}
	if err := tx.Commit(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not refresh session"})
		return
	}

	setRefreshCookie(c, newToken, expiresAt)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}

func Logout(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err == nil && refreshToken != "" {
		_, err := config.DB.Exec(
			c.Request.Context(),
			`UPDATE sessions
             SET revoked_at = CURRENT_TIMESTAMP
             WHERE refresh_token_hash = $1 AND revoked_at IS NULL`,
			hashRefreshToken(refreshToken),
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not log out"})
			return
		}
	}

	setRefreshCookie(c, "", time.Unix(0, 0))
	c.Status(http.StatusNoContent)
}

func ForgotPassword(c *gin.Context) {

	var input struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Enter a valid email address"})
		return
	}

	var userID int

	err := config.DB.QueryRow(
		c.Request.Context(),
		`SELECT id FROM users WHERE email = $1 AND password_hash IS NOT NULL`,
		input.Email,
	).Scan(&userID)
	const resetMessage = "If an account exists for this email, we'll send a reset code."

	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusOK, gin.H{"message": resetMessage})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not process password reset"})
		return
	}

	code, err := services.GenerateVerificationCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate verification code"})
		return
	}

	codeHash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not hash verification code"})
		return
	}

	ctx := c.Request.Context()

	result, err := config.DB.Exec(ctx,
		`INSERT INTO pending_password_resets (user_id, code_hash, expires_at)
	 VALUES ($1, $2, CURRENT_TIMESTAMP + INTERVAL '10 minutes')
	 ON CONFLICT (user_id) DO UPDATE
	 SET code_hash = EXCLUDED.code_hash,
	     reset_token_hash = NULL,
	     expires_at = EXCLUDED.expires_at,
	     attempts = 0
	 WHERE pending_password_resets.expires_at <= CURRENT_TIMESTAMP`,
		userID, string(codeHash),
	)
	if err != nil {
		log.Printf("could not save password reset: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not process password reset"})
		return
	}

	if result.RowsAffected() == 1 {
		if err := services.SendPasswordResetEmail(input.Email, code); err != nil {
			log.Printf("could not send password reset email: %v", err)

			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer cancel()

			if _, err := config.DB.Exec(cleanupCtx,
				`DELETE FROM pending_password_resets
			 WHERE user_id = $1 AND code_hash = $2`,
				userID, string(codeHash),
			); err != nil {
				log.Printf("could not clean up password reset for user %d: %v", userID, err)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": resetMessage})

}

func VerifyPasswordReset(c *gin.Context) {
	const maxAttempts = 3

	var input struct {
		Email string `json:"email" binding:"required,email"`
		Code  string `json:"code" binding:"required,len=6,number"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Enter a valid email and six-digit code"})
		return
	}

	ctx := c.Request.Context()
	internalError := func() {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not verify password reset"})
	}

	tx, err := config.DB.Begin(ctx)
	if err != nil {
		internalError()
		return
	}
	defer tx.Rollback(ctx)

	var userID, attempts int
	var codeHash string
	var expiresAt time.Time

	err = tx.QueryRow(ctx,
		`SELECT user_id, code_hash, expires_at, attempts
	 FROM pending_password_resets
	 WHERE user_id = (SELECT id FROM users WHERE email = $1)
	   AND code_hash IS NOT NULL
	 FOR UPDATE`,
		input.Email,
	).Scan(&userID, &codeHash, &expiresAt, &attempts)

	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusGone, gin.H{
			"error":         "No active reset code. Request a new one",
			"restart_reset": true,
		})
		return
	}
	if err != nil {
		internalError()
		return
	}

	deleteResetAndRestart := func(message string) {
		if _, err := tx.Exec(ctx,
			`DELETE FROM pending_password_resets WHERE user_id = $1`,
			userID,
		); err != nil {
			internalError()
			return
		}

		if err := tx.Commit(ctx); err != nil {
			internalError()
			return
		}

		c.JSON(http.StatusGone, gin.H{
			"error":         message,
			"restart_reset": true,
		})
	}

	if !time.Now().Before(expiresAt) || attempts >= maxAttempts {
		deleteResetAndRestart("Reset code is no longer valid. Request a new one")
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(codeHash), []byte(input.Code))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		attempts++

		if attempts >= maxAttempts {
			deleteResetAndRestart("Too many incorrect codes. Request a new one")
			return
		}

		if _, err := tx.Exec(ctx,
			`UPDATE pending_password_resets SET attempts = $1 WHERE user_id = $2`,
			attempts, userID,
		); err != nil {
			internalError()
			return
		}

		if err := tx.Commit(ctx); err != nil {
			internalError()
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error":              "Incorrect reset code",
			"attempts_remaining": maxAttempts - attempts,
		})
		return
	}
	if err != nil {
		internalError()
		return
	}

	// Exchange the emailed code for a one-time reset token.
	resetToken := rand.Text()
	_, err = tx.Exec(ctx,
		`UPDATE pending_password_resets
	 SET code_hash = NULL,
	     reset_token_hash = $1,
	     expires_at = clock_timestamp() + INTERVAL '10 minutes',
	     attempts = 0
	 WHERE user_id = $2`,
		hashRefreshToken(resetToken), userID,
	)
	if err != nil {
		internalError()
		return
	}

	if err := tx.Commit(ctx); err != nil {
		internalError()
		return
	}

	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"reset_token": resetToken})

}

func ResetPassword(c *gin.Context) {
	var input struct {
		ResetToken  string `json:"reset_token" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Enter a reset token and new password"})
		return
	}

	if len(input.NewPassword) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password exceeds 72 bytes"})
		return
	}

	ctx := c.Request.Context()
	internalError := func(err error) {
		log.Printf("password reset failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not reset password"})
	}

	tx, err := config.DB.Begin(ctx)
	if err != nil {
		internalError(err)
		return
	}
	defer tx.Rollback(ctx)

	var userID int
	var expiresAt time.Time

	err = tx.QueryRow(ctx,
		`SELECT user_id, expires_at
		 FROM pending_password_resets
		 WHERE reset_token_hash = $1
		 FOR UPDATE`,
		hashRefreshToken(input.ResetToken),
	).Scan(&userID, &expiresAt)

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		internalError(err)
		return
	}

	if errors.Is(err, pgx.ErrNoRows) || !time.Now().Before(expiresAt) {
		c.JSON(http.StatusGone, gin.H{
			"error":         "Invalid or expired reset token. Request a new code",
			"restart_reset": true,
		})
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		internalError(err)
		return
	}

	if _, err := tx.Exec(ctx,
		`UPDATE users SET password_hash = $1 WHERE id = $2`,
		string(passwordHash), userID,
	); err != nil {
		internalError(err)
		return
	}

	if _, err := tx.Exec(ctx,
		`UPDATE sessions
		 SET revoked_at = CURRENT_TIMESTAMP
		 WHERE user_id = $1 AND revoked_at IS NULL`,
		userID,
	); err != nil {
		internalError(err)
		return
	}

	if _, err := tx.Exec(ctx,
		`DELETE FROM pending_password_resets WHERE user_id = $1`,
		userID,
	); err != nil {
		internalError(err)
		return
	}

	if err := tx.Commit(ctx); err != nil {
		internalError(err)
		return
	}

	c.Status(http.StatusNoContent)
}
