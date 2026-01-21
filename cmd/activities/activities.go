package activities

import (
	"github.com/spf13/cobra"
)

// NewActivitiesCmd creates the activities command group
func NewActivitiesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "activities",
		Short: "View and manage activities",
		Long: `View your Strava activities.

Examples:
  strava-cli activities list
  strava-cli activities list --limit 20
  strava-cli activities show 1234567890`,
	}

	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newShowCmd())

	return cmd
}
