package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"strava-cli/cmd/activities"
	"strava-cli/cmd/auth"
	"strava-cli/cmd/stats"
)

var rootCmd = &cobra.Command{
	Use:   "strava-cli",
	Short: "A CLI tool for Strava runners",
	Long: `strava-cli is a command-line interface for viewing your Strava running statistics.

Get quick summaries of your training, track your progress, and analyze your performance
directly from the terminal.

To get started, authenticate with Strava:
  strava-cli auth login

Then view your stats:
  strava-cli stats today
  strava-cli stats week
  strava-cli stats month`,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	// Add command groups
	rootCmd.AddCommand(auth.NewAuthCmd())
	rootCmd.AddCommand(stats.NewStatsCmd())
	rootCmd.AddCommand(activities.NewActivitiesCmd())

	// Global flags
	rootCmd.PersistentFlags().Bool("no-color", false, "Disable colored output")
}
