package stats

import (
	"fmt"

	"strava-cli/internal/api"
	"strava-cli/internal/config"
	"strava-cli/internal/stats"
	"strava-cli/internal/ui"

	"github.com/spf13/cobra"
)

func newTodayCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "today",
		Short: "Show today's running stats",
		Long:  "Display your running statistics for today.",
		RunE:  runToday,
	}

	addCommonFlags(cmd)
	return cmd
}

func runToday(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	spinner, _ := ui.ShowSpinner("Fetching today's activities...")

	client := api.NewClient(cfg)
	start, end := stats.GetTodayRange()

	activities, err := client.GetRunActivities(start, end)
	if spinner != nil {
		spinner.Stop()
	}
	if err != nil {
		return fmt.Errorf("failed to fetch activities: %w", err)
	}

	periodStats := stats.Calculate(activities, "Today", start, end)

	renderStats(periodStats)
	return nil
}

func renderStats(s *stats.PeriodStats) {
	if simple {
		ui.RenderSimpleStats(s)
		return
	}

	if metric != "" {
		ui.RenderMetricOnly(s, metric)
		return
	}

	ui.RenderStats(s)
}
