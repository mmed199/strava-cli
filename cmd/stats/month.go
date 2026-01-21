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

func newMonthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "month",
		Short: "Show this month's running stats",
		Long:  "Display your running statistics for the current month.",
		RunE:  runMonth,
	}

	addCommonFlags(cmd)
	return cmd
}

func runMonth(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	spinner, _ := ui.ShowSpinner("Fetching this month's activities...")

	client := api.NewClient(cfg)
	start, end := stats.GetMonthRange()

	activities, err := client.GetRunActivities(start, end)
	if spinner != nil {
		spinner.Stop()
	}
	if err != nil {
		return fmt.Errorf("failed to fetch activities: %w", err)
	}

	monthName := time.Now().Format("January 2006")
	periodStats := stats.Calculate(activities, monthName, start, end)

	renderStats(periodStats)
	return nil
}
