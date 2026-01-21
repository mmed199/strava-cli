package activities

import (
	"fmt"

	"strava-cli/internal/api"
	"strava-cli/internal/config"
	"strava-cli/internal/models"
	"strava-cli/internal/stats"
	"strava-cli/internal/ui"

	"github.com/charmbracelet/lipgloss"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var (
	limit    int
	allTypes bool
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List recent activities",
		Long: `List your recent running activities.

Examples:
  strava-cli activities list
  strava-cli activities list --limit 20
  strava-cli activities list --all`,
		RunE: runList,
	}

	cmd.Flags().IntVarP(&limit, "limit", "n", 10, "Number of activities to show")
	cmd.Flags().BoolVar(&allTypes, "all", false, "Include all activity types, not just runs")

	return cmd
}

func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	spinner, _ := ui.ShowSpinner("Fetching activities...")

	client := api.NewClient(cfg)
	activities, err := client.GetRecentActivities(limit, !allTypes)
	if spinner != nil {
		spinner.Stop()
	}
	if err != nil {
		return fmt.Errorf("failed to fetch activities: %w", err)
	}

	renderActivityList(activities)
	return nil
}

func renderActivityList(activities []models.Activity) {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FC4C02")).
		Render("🏃 Recent Activities")

	pterm.Println()
	pterm.Println(title)
	pterm.Println()

	if len(activities) == 0 {
		pterm.Warning.Println("No activities found")
		return
	}

	data := pterm.TableData{
		{"ID", "Date", "Name", "Distance", "Duration", "Pace", "Elevation"},
	}

	for _, a := range activities {
		typeIcon := getActivityIcon(a.SportType)
		data = append(data, []string{
			fmt.Sprintf("%d", a.ID),
			a.StartDateLocal.Format("Jan 2, 2006"),
			typeIcon + " " + truncateName(a.Name, 25),
			stats.FormatDistance(a.DistanceKm()),
			stats.FormatDuration(a.MovingTime),
			stats.FormatPace(a.PaceMinPerKm()),
			stats.FormatElevation(a.TotalElevationGain),
		})
	}

	pterm.DefaultTable.
		WithHasHeader(true).
		WithBoxed(true).
		WithHeaderStyle(pterm.NewStyle(pterm.FgLightWhite, pterm.Bold)).
		WithData(data).
		Render()

	pterm.Println()
	pterm.Println(lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280")).Render(
		fmt.Sprintf("Showing %d activities • Use 'strava-cli activities show <id>' for details", len(activities)),
	))
	pterm.Println()
}

func getActivityIcon(sportType string) string {
	switch sportType {
	case "Run":
		return "🏃"
	case "TrailRun":
		return "⛰️"
	case "VirtualRun":
		return "🎮"
	case "Ride", "VirtualRide":
		return "🚴"
	case "Swim":
		return "🏊"
	case "Walk":
		return "🚶"
	case "Hike":
		return "🥾"
	default:
		return "🏅"
	}
}

func truncateName(name string, maxLen int) string {
	if len(name) <= maxLen {
		return name
	}
	return name[:maxLen-3] + "..."
}
