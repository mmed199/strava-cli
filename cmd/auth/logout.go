package auth

import (
	"fmt"

	"strava-cli/internal/config"
	"strava-cli/internal/ui"

	"github.com/spf13/cobra"
)

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove stored Strava credentials",
		Long:  "Removes all stored authentication tokens and credentials from your local machine.",
		RunE:  runLogout,
	}
}

func runLogout(cmd *cobra.Command, args []string) error {
	if !config.Exists() {
		fmt.Println(ui.Warning("No credentials found - already logged out"))
		return nil
	}

	if err := config.Delete(); err != nil {
		return fmt.Errorf("failed to remove credentials: %w", err)
	}

	fmt.Println(ui.Success("Successfully logged out"))
	fmt.Println(ui.Muted("All credentials have been removed from your machine."))

	return nil
}
