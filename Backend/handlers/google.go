package handlers

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const googleSignInCookie = "google_signin"

var googleSigningKeys = oidc.NewRemoteKeySet(
	oidc.ClientContext(context.Background(), &http.Client{Timeout: 10 * time.Second}),
	"https://www.googleapis.com/oauth2/v3/certs",
)

func StartGoogleSignIn(c *gin.Context) {
	cfg := googleOAuthConfig()
	if cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.RedirectURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Google sign-in is not configured"})
		return
	}

	state := rand.Text()
	verifier := oauth2.GenerateVerifier()
	setGoogleSignInCookie(c, state+"."+verifier, 600)

	c.Header("Cache-Control", "no-store")
	c.Redirect(http.StatusFound, cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)))
}

func GoogleCallback(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")

	cookie, err := c.Cookie(googleSignInCookie)
	savedState, verifier, ok := strings.Cut(cookie, ".")
	state := c.Query("state")
	if err != nil || !ok || state == "" || verifier == "" ||
		subtle.ConstantTimeCompare([]byte(state), []byte(savedState)) != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Start Google sign-in again"})
		return
	}

	setGoogleSignInCookie(c, "", -1)

	code := c.Query("code")
	if c.Query("error") != "" || code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Google sign-in was not completed"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	cfg := googleOAuthConfig()
	token, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Could not exchange Google's sign-in code"})
		return
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Google did not return an ID token"})
		return
	}

	idToken, err := oidc.NewVerifier(
		"https://accounts.google.com",
		googleSigningKeys,
		&oidc.Config{ClientID: cfg.ClientID},
	).Verify(ctx, rawIDToken)
	if err != nil || idToken.Subject == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Could not verify Google identity"})
		return
	}

	finishGoogleSignIn(c, idToken)
}

func googleOAuthConfig() oauth2.Config {
	return oauth2.Config{
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("GOOGLE_REDIRECT_URI"),
		Scopes:       []string{"openid", "email"},
		Endpoint:     google.Endpoint,
	}
}

func setGoogleSignInCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     googleSignInCookie,
		Value:    value,
		Path:     "/auth/google/callback",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   os.Getenv("ENV") == "production",
		SameSite: http.SameSiteLaxMode,
	})
}
