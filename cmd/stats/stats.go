package stats

import (
	"github.com/spf13/cobra"
)

// Flags
var (
	simple bool
	metric string
)

// NewStatsCmd creates the stats command group
func NewStatsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "View running statistics",
		Long: `View your running statistics for different time periods.

Examples:
  strava-cli stats today
  strava-cli stats week
  strava-cli stats month
  strava-cli stats custom --from 2026-01-01 --to 2026-01-15`,
	}

	// Add subcommands
	cmd.AddCommand(newTodayCmd())
	cmd.AddCommand(newWeekCmd())
	cmd.AddCommand(newMonthCmd())
	cmd.AddCommand(newCustomCmd())

	return cmd
}

// addCommonFlags adds flags common to all stats commands
func addCommonFlags(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&simple, "simple", false, "Show only basic stats (runs, distance, time)")
	cmd.Flags().StringVar(&metric, "metric", "", "Show only a specific metric (pace, distance, elevation, time)")
}
