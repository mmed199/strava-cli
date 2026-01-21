package auth

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"strava-cli/internal/api"
	"strava-cli/internal/config"
	"strava-cli/internal/ui"

	"github.com/spf13/cobra"
)

func newLoginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Authenticate with Strava",
		Long: `Authenticate with Strava using OAuth2.

This command will:
1. Ask for your Strava API credentials (if not already configured)
2. Open your browser to authorize the application
3. Save the authentication tokens locally

To get your API credentials:
1. Go to https://www.strava.com/settings/api
2. Create an application (or use an existing one)
3. Copy the Client ID and Client Secret`,
		RunE: runLogin,
	}
}

func runLogin(cmd *cobra.Command, args []string) error {
	fmt.Println(ui.Title("🏃 Strava CLI Authentication"))
	fmt.Println()

	// Load or create config
	cfg, err := config.Load()
	if err != nil {
		cfg = &config.Config{}
	}

	// Check if credentials are configured
	if !cfg.HasCredentials() {
		fmt.Println(ui.Info("First, we need your Strava API credentials."))
		fmt.Println()
		fmt.Println(ui.Muted("Create an API application at: https://www.strava.com/settings/api"))
		fmt.Println()

		reader := bufio.NewReader(os.Stdin)

		fmt.Print(ui.Bold("Client ID: "))
		clientID, _ := reader.ReadString('\n')
		cfg.ClientID = strings.TrimSpace(clientID)

		fmt.Print(ui.Bold("Client Secret: "))
		clientSecret, _ := reader.ReadString('\n')
		cfg.ClientSecret = strings.TrimSpace(clientSecret)

		if cfg.ClientID == "" || cfg.ClientSecret == "" {
			return fmt.Errorf("client ID and secret are required")
		}

		// Save credentials early
		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save credentials: %w", err)
		}
		fmt.Println(ui.Success("Credentials saved"))
		fmt.Println()
	}

	// Start the OAuth flow
	fmt.Println(ui.Info("Starting OAuth flow..."))
	fmt.Println()

	// Start local callback server
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	codeChan, errChan, server := api.StartCallbackServer(ctx)
	defer server.Shutdown(context.Background())

	// Get authorization URL and open browser
	authURL := api.GetAuthorizationURL(cfg.ClientID)

	fmt.Println(ui.Muted("Opening browser for authorization..."))
	fmt.Println()
	fmt.Println(ui.Muted("If the browser doesn't open, visit this URL:"))
	fmt.Println(authURL)
	fmt.Println()

	// Try to open browser
	openBrowser(authURL)

	fmt.Println(ui.Muted("Waiting for authorization..."))

	// Wait for callback or timeout
	var code string
	select {
	case code = <-codeChan:
		// Success
	case err := <-errChan:
		return err
	case <-ctx.Done():
		return fmt.Errorf("authorization timed out")
	}

	fmt.Println(ui.Success("Authorization received"))
	fmt.Println()

	// Exchange code for tokens
	fmt.Println(ui.Muted("Exchanging code for tokens..."))

	tokenResp, err := api.ExchangeCodeForToken(cfg.ClientID, cfg.ClientSecret, code)
	if err != nil {
		return fmt.Errorf("failed to exchange code: %w", err)
	}

	// Update config with tokens
	cfg.AccessToken = tokenResp.AccessToken
	cfg.RefreshToken = tokenResp.RefreshToken
	cfg.TokenExpiry = time.Unix(tokenResp.ExpiresAt, 0)
	cfg.AthleteID = tokenResp.Athlete.ID

	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save tokens: %w", err)
	}

	fmt.Println()
	fmt.Println(ui.Success(fmt.Sprintf("Successfully authenticated as %s %s!", tokenResp.Athlete.FirstName, tokenResp.Athlete.LastName)))
	fmt.Println()
	fmt.Println(ui.Muted("You can now use strava-cli commands to view your activities."))

	return nil
}

func openBrowser(url string) {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	default:
		return
	}

	cmd.Start()
}
