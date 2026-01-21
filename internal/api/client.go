package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"strava-cli/internal/config"
)

const (
	baseURL = "https://www.strava.com/api/v3"
)

// Client is the Strava API client
type Client struct {
	config     *config.Config
	httpClient *http.Client
}

// NewClient creates a new Strava API client
func NewClient(cfg *config.Config) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// doRequest performs an authenticated API request
func (c *Client) doRequest(method, endpoint string) (*http.Response, error) {
	// Ensure we have a valid token before making the request
	if err := EnsureValidToken(c.config); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, baseURL+endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.config.AccessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()
		// Try to refresh the token and retry once
		if err := RefreshAccessToken(c.config); err != nil {
			return nil, fmt.Errorf("authentication failed: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.config.AccessToken)
		return c.httpClient.Do(req)
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		resp.Body.Close()
		return nil, fmt.Errorf("rate limit exceeded - please wait a few minutes and try again")
	}

	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, fmt.Errorf("API error: status %d", resp.StatusCode)
	}

	return resp, nil
}

// Get performs a GET request to the Strava API
func (c *Client) Get(endpoint string, result interface{}) error {
	resp, err := c.doRequest(http.MethodGet, endpoint)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return nil
}

// GetAthlete fetches the authenticated athlete's profile
func (c *Client) GetAthlete() (*AthleteProfile, error) {
	var athlete AthleteProfile
	if err := c.Get("/athlete", &athlete); err != nil {
		return nil, err
	}
	return &athlete, nil
}

// AthleteProfile represents the authenticated athlete
type AthleteProfile struct {
	ID        int64  `json:"id"`
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
	City      string `json:"city"`
	Country   string `json:"country"`
}
