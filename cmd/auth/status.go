package auth

import (
	"fmt"
	"time"

	"github.com/pterm/pterm"
	"github.com/spf13/cobra"

	"strava-cli/internal/api"
	"strava-cli/internal/config"
	"strava-cli/internal/ui"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show current authentication status",
		Long:  "Displays information about your current Strava authentication state.",
		RunE:  runStatus,
	}
}

func runStatus(cmd *cobra.Command, args []string) error {
	fmt.Println(ui.Title("🔐 Authentication Status"))
	fmt.Println()

	cfg, err := config.Load()
	if err != nil {
		fmt.Println(ui.Error("Not authenticated"))
		fmt.Println()
		fmt.Println(ui.Muted("Run 'strava-cli auth login' to authenticate."))
		return nil
	}

	// Check if we have credentials
	if !cfg.HasCredentials() {
		fmt.Println(ui.Error("No API credentials configured"))
		fmt.Println()
		fmt.Println(ui.Muted("Run 'strava-cli auth login' to set up credentials."))
		return nil
	}

	fmt.Println(ui.Success("API credentials configured"))

	// Check token status
	if cfg.AccessToken == "" {
		fmt.Println(ui.Warning("No access token - run 'strava-cli auth login' to authenticate"))
		return nil
	}

	if cfg.IsTokenExpired() {
		fmt.Println(ui.Warning("Access token expired"))
		fmt.Println(ui.Muted("Token will be refreshed automatically on next API call."))
	} else {
		expiresIn := time.Until(cfg.TokenExpiry).Round(time.Minute)
		fmt.Println(ui.Success(fmt.Sprintf("Access token valid (expires in %s)", expiresIn)))
	}

	// Try to fetch athlete info
	fmt.Println()
	spinner, _ := pterm.DefaultSpinner.Start(ui.Muted("Fetching athlete info..."))
	client := api.NewClient(cfg)
	athlete, err := client.GetAthlete()
	if err != nil {
		fmt.Println(ui.Warning(fmt.Sprintf("Could not fetch athlete info: %s", err)))
		return nil
	}
	spinner.UpdateText("") // clear spinner text
	spinner.Stop()

	fmt.Println()
	fmt.Println(ui.Bold("Athlete:"))
	fmt.Printf("  Name:     %s %s\n", athlete.FirstName, athlete.LastName)
	fmt.Printf("  ID:       %d\n", athlete.ID)
	if athlete.City != "" || athlete.Country != "" {
		location := athlete.City
		if location != "" && athlete.Country != "" {
			location += ", "
		}
		location += athlete.Country
		fmt.Printf("  Location: %s\n", location)
	}

	return nil
}
