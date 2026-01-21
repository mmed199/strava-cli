package stats

import (
	"fmt"

	"strava-cli/internal/api"
	"strava-cli/internal/config"
	"strava-cli/internal/stats"
	"strava-cli/internal/ui"

	"github.com/spf13/cobra"
)

func newWeekCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "week",
		Short: "Show this week's running stats",
		Long:  "Display your running statistics for the current week (Monday to Sunday).",
		RunE:  runWeek,
	}

	addCommonFlags(cmd)
	return cmd
}

func runWeek(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	spinner, _ := ui.ShowSpinner("Fetching this week's activities...")

	client := api.NewClient(cfg)
	start, end := stats.GetWeekRange()

	activities, err := client.GetRunActivities(start, end)
	if spinner != nil {
		spinner.Stop()
	}
	if err != nil {
		return fmt.Errorf("failed to fetch activities: %w", err)
	}

	periodStats := stats.Calculate(activities, "This Week", start, end)

	renderStats(periodStats)
	return nil
}
