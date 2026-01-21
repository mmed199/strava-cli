package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"strava-cli/internal/config"
)

const (
	stravaAuthURL  = "https://www.strava.com/oauth/authorize"
	stravaTokenURL = "https://www.strava.com/oauth/token"
	redirectURI    = "http://localhost:8080/callback"
	scopes         = "read,activity:read_all"
)

// TokenResponse represents the OAuth token response from Strava
type TokenResponse struct {
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	ExpiresAt    int64   `json:"expires_at"`
	ExpiresIn    int     `json:"expires_in"`
	TokenType    string  `json:"token_type"`
	Athlete      Athlete `json:"athlete"`
}

// Athlete represents basic athlete info returned during auth
type Athlete struct {
	ID        int64  `json:"id"`
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
}

// AuthResult is returned after successful authentication
type AuthResult struct {
	AthleteID   int64
	AthleteName string
}

// GetAuthorizationURL builds the Strava OAuth authorization URL
func GetAuthorizationURL(clientID string) string {
	params := url.Values{
		"client_id":     {clientID},
		"redirect_uri":  {redirectURI},
		"response_type": {"code"},
		"scope":         {scopes},
	}
	return stravaAuthURL + "?" + params.Encode()
}

// StartCallbackServer starts a local HTTP server to receive the OAuth callback
// Returns a channel that will receive the authorization code
func StartCallbackServer(ctx context.Context) (chan string, chan error, *http.Server) {
	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		errorParam := r.URL.Query().Get("error")

		if errorParam != "" {
			errChan <- fmt.Errorf("authorization denied: %s", errorParam)
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<html><body><h1>❌ Authorization Failed</h1><p>You can close this window.</p></body></html>`)
			return
		}

		if code == "" {
			errChan <- fmt.Errorf("no authorization code received")
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<html><body><h1>❌ Error</h1><p>No authorization code received.</p></body></html>`)
			return
		}

		codeChan <- code
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body><h1>✅ Authorization Successful!</h1><p>You can close this window and return to the terminal.</p></body></html>`)
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			errChan <- fmt.Errorf("callback server error: %w", err)
		}
	}()

	return codeChan, errChan, server
}

// ExchangeCodeForToken exchanges the authorization code for access and refresh tokens
func ExchangeCodeForToken(clientID, clientSecret, code string) (*TokenResponse, error) {
	data := url.Values{
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"code":          {code},
		"grant_type":    {"authorization_code"},
	}

	resp, err := http.Post(stravaTokenURL, "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed with status: %d", resp.StatusCode)
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("failed to decode token response: %w", err)
	}

	return &tokenResp, nil
}

// RefreshAccessToken uses the refresh token to get a new access token
func RefreshAccessToken(cfg *config.Config) error {
	data := url.Values{
		"client_id":     {cfg.ClientID},
		"client_secret": {cfg.ClientSecret},
		"refresh_token": {cfg.RefreshToken},
		"grant_type":    {"refresh_token"},
	}

	resp, err := http.Post(stravaTokenURL, "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to refresh token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token refresh failed with status: %d - please run 'strava-cli auth login' again", resp.StatusCode)
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("failed to decode refresh response: %w", err)
	}

	// Update config with new tokens
	cfg.AccessToken = tokenResp.AccessToken
	cfg.RefreshToken = tokenResp.RefreshToken
	cfg.TokenExpiry = time.Unix(tokenResp.ExpiresAt, 0)

	// Save updated config
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save refreshed tokens: %w", err)
	}

	return nil
}

// EnsureValidToken checks if the token is valid and refreshes it if needed
func EnsureValidToken(cfg *config.Config) error {
	if cfg.HasValidToken() {
		return nil
	}

	if cfg.RefreshToken == "" {
		return fmt.Errorf("no refresh token available - please run 'strava-cli auth login'")
	}

	return RefreshAccessToken(cfg)
}
