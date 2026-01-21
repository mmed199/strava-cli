package stats

import (
	"fmt"
	"time"

	"strava-cli/internal/api"
	"strava-cli/internal/config"
	"strava-cli/internal/stats"
	"strava-cli/internal/ui"

	"github.com/spf13/cobra"
)

var (
	fromDate string
	toDate   string
)

func newCustomCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "custom",
		Short: "Show running stats for a custom date range",
		Long: `Display your running statistics for a custom date range.

Examples:
  strava-cli stats custom --from 2026-01-01 --to 2026-01-15
  strava-cli stats custom --from 2025-12-01 --to 2025-12-31`,
		RunE: runCustom,
	}

	cmd.Flags().StringVar(&fromDate, "from", "", "Start date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&toDate, "to", "", "End date (YYYY-MM-DD)")
	cmd.MarkFlagRequired("from")
	cmd.MarkFlagRequired("to")

	addCommonFlags(cmd)
	return cmd
}

func runCustom(cmd *cobra.Command, args []string) error {
	// Validate dates
	start, end, err := stats.ParseDateRange(fromDate, toDate)
	if err != nil {
		return fmt.Errorf("invalid date format (use YYYY-MM-DD): %w", err)
	}

	if start.After(end) {
		return fmt.Errorf("start date must be before end date")
	}

	if end.After(time.Now()) {
		return fmt.Errorf("cannot fetch activities from the future")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	spinner, _ := ui.ShowSpinner("Fetching activities...")

	client := api.NewClient(cfg)

	activities, err := client.GetRunActivities(start, end)
	if spinner != nil {
		spinner.Stop()
	}
	if err != nil {
		return fmt.Errorf("failed to fetch activities: %w", err)
	}

	periodName := "Custom Range"
	periodStats := stats.Calculate(activities, periodName, start, end)

	renderStats(periodStats)
	return nil
}
