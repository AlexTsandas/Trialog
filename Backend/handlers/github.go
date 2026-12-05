package handlers

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

const githubSignInCookie = "github_signin"

func githubOAuthConfig() oauth2.Config {
	endpoint := github.Endpoint
	endpoint.AuthStyle = oauth2.AuthStyleInParams

	return oauth2.Config{
		ClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("GITHUB_REDIRECT_URI"),
		Scopes:       []string{"user:email"},
		Endpoint:     endpoint,
	}
}

func StartGitHubSignIn(c *gin.Context) {
	cfg := githubOAuthConfig()
	if cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.RedirectURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "GitHub sign-in is not configured"})
		return
	}

	state := rand.Text()
	verifier := oauth2.GenerateVerifier()
	setGitHubSignInCookie(c, state+"."+verifier, 600)

	c.Header("Cache-Control", "no-store")
	c.Redirect(http.StatusFound, cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)))
}

func GitHubCallback(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")

	cookie, err := c.Cookie(githubSignInCookie)
	savedState, verifier, ok := strings.Cut(cookie, ".")
	state := c.Query("state")
	if err != nil || !ok || state == "" || verifier == "" ||
		subtle.ConstantTimeCompare([]byte(state), []byte(savedState)) != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Start GitHub sign-in again"})
		return
	}

	setGitHubSignInCookie(c, "", -1)

	code := c.Query("code")
	if c.Query("error") != "" || code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "GitHub sign-in was not completed"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	cfg := githubOAuthConfig()
	token, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Could not exchange GitHub's sign-in code"})
		return
	}

	client := cfg.Client(ctx, token)
	var user struct {
		ID int64 `json:"id"`
	}
	if _, err := readGitHubJSON(ctx, client, "/user", &user); err != nil || user.ID <= 0 {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Could not read your GitHub account"})
		return
	}

	subject := strconv.FormatInt(user.ID, 10)
	finishOAuthSignIn(c, githubProvider, subject, func() (string, error) {
		return readGitHubSignupEmail(ctx, client)
	})
}

func CompleteGitHubSignUp(c *gin.Context) {
	completeOAuthSignUp(c, githubProvider)
}

func readGitHubSignupEmail(ctx context.Context, client *http.Client) (string, error) {
	for page := 1; ; page++ {
		var emails []struct {
			Email    string `json:"email"`
			Primary  bool   `json:"primary"`
			Verified bool   `json:"verified"`
		}

		path := fmt.Sprintf("/user/emails?per_page=100&page=%d", page)
		hasNextPage, err := readGitHubJSON(ctx, client, path, &emails)
		if err != nil {
			return "", err
		}
		for _, email := range emails {
			if email.Primary && email.Verified && email.Email != "" {
				return email.Email, nil
			}
		}
		if !hasNextPage {
			return "", nil
		}
	}
}

func readGitHubJSON(ctx context.Context, client *http.Client, path string, dst any) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com"+path, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")

	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return false, err
	}

	return strings.Contains(resp.Header.Get("Link"), `rel="next"`), nil
}

func setGitHubSignInCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     githubSignInCookie,
		Value:    value,
		Path:     "/auth/github/callback",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   os.Getenv("ENV") == "production",
		SameSite: http.SameSiteLaxMode,
	})
}
