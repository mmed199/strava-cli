package activities

import (
	"fmt"
	"strconv"

	"strava-cli/internal/api"
	"strava-cli/internal/config"
	"strava-cli/internal/stats"
	"strava-cli/internal/ui"

	"github.com/charmbracelet/lipgloss"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

func newShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show <activity-id>",
		Short: "Show details of a specific activity",
		Long: `Display detailed information about a specific activity.

Examples:
  strava-cli activities show 1234567890`,
		Args: cobra.ExactArgs(1),
		RunE: runShow,
	}

	return cmd
}

func runShow(cmd *cobra.Command, args []string) error {
	activityID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid activity ID: %s", args[0])
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	spinner, _ := ui.ShowSpinner("Fetching activity details...")

	client := api.NewClient(cfg)
	activity, err := client.GetActivity(activityID)
	if spinner != nil {
		spinner.Stop()
	}
	if err != nil {
		return fmt.Errorf("failed to fetch activity: %w", err)
	}

	renderActivityDetails(activity)
	return nil
}

func renderActivityDetails(a *api.DetailedActivity) {
	// Title with activity name
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FC4C02")).
		Render(getActivityIcon(a.SportType) + " " + a.Name)

	dateStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280"))

	pterm.Println()
	pterm.Println(title)
	pterm.Println(dateStyle.Render(a.StartDateLocal.Format("Monday, January 2, 2006 at 3:04 PM")))
	pterm.Println()

	// Main stats section
	sectionTitle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#3B82F6")).
		Render("📊 Stats")

	pterm.Println(sectionTitle)
	pterm.Println()

	mainData := pterm.TableData{
		{"Metric", "Value"},
		{"Distance", stats.FormatDistance(a.Distance / 1000)},
		{"Moving Time", stats.FormatDuration(a.MovingTime)},
		{"Elapsed Time", stats.FormatDuration(a.ElapsedTime)},
		{"Avg Pace", stats.FormatPace(a.PaceMinPerKm())},
		{"Elevation Gain", stats.FormatElevation(a.TotalElevationGain)},
	}

	if a.MaxSpeed > 0 {
		// Convert m/s to pace (min/km)
		maxPace := 1000 / (a.MaxSpeed * 60)
		mainData = append(mainData, []string{"Best Pace", stats.FormatPace(maxPace)})
	}

	if a.Calories > 0 {
		mainData = append(mainData, []string{"Calories", fmt.Sprintf("%.0f kcal", a.Calories)})
	}

	pterm.DefaultTable.
		WithHasHeader(true).
		WithBoxed(true).
		WithHeaderStyle(pterm.NewStyle(pterm.FgLightWhite, pterm.Bold)).
		WithData(mainData).
		Render()

	pterm.Println()

	// Heart rate section (if available)
	if a.HasHeartrate && a.AverageHeartrate > 0 {
		hrTitle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#EF4444")).
			Render("❤️ Heart Rate")

		pterm.Println(hrTitle)
		pterm.Println()

		hrData := pterm.TableData{
			{"Metric", "Value"},
			{"Average HR", fmt.Sprintf("%.0f bpm", a.AverageHeartrate)},
		}

		if a.MaxHeartrate > 0 {
			hrData = append(hrData, []string{"Max HR", fmt.Sprintf("%.0f bpm", a.MaxHeartrate)})
		}

		pterm.DefaultTable.
			WithHasHeader(true).
			WithBoxed(true).
			WithHeaderStyle(pterm.NewStyle(pterm.FgLightWhite, pterm.Bold)).
			WithData(hrData).
			Render()

		pterm.Println()
	}

	// Cadence section (if available)
	if a.AverageCadence > 0 {
		cadenceTitle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#22C55E")).
			Render("👟 Cadence")

		pterm.Println(cadenceTitle)
		pterm.Println()

		cadenceData := pterm.TableData{
			{"Metric", "Value"},
			{"Avg Cadence", fmt.Sprintf("%.0f spm", a.AverageCadence*2)}, // Strava reports as steps/2
		}

		pterm.DefaultTable.
			WithHasHeader(true).
			WithBoxed(true).
			WithHeaderStyle(pterm.NewStyle(pterm.FgLightWhite, pterm.Bold)).
			WithData(cadenceData).
			Render()

		pterm.Println()
	}

	// Splits section (if available)
	if len(a.SplitsMetric) > 0 {
		splitsTitle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#F59E0B")).
			Render("📏 Splits (per km)")

		pterm.Println(splitsTitle)
		pterm.Println()

		splitsData := pterm.TableData{
			{"Km", "Pace", "Elevation", "HR"},
		}

		for i, split := range a.SplitsMetric {
			pace := 0.0
			if split.Distance > 0 {
				pace = (float64(split.MovingTime) / split.Distance) * 1000 / 60
			}

			hr := "-"
			if split.AverageHeartrate > 0 {
				hr = fmt.Sprintf("%.0f", split.AverageHeartrate)
			}

			splitsData = append(splitsData, []string{
				fmt.Sprintf("%d", i+1),
				stats.FormatPace(pace),
				stats.FormatElevation(split.ElevationDifference),
				hr,
			})
		}

		pterm.DefaultTable.
			WithHasHeader(true).
			WithBoxed(true).
			WithHeaderStyle(pterm.NewStyle(pterm.FgLightWhite, pterm.Bold)).
			WithData(splitsData).
			Render()

		pterm.Println()
	}

	// Description (if available)
	if a.Description != "" {
		descTitle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#6B7280")).
			Render("📝 Description")

		pterm.Println(descTitle)
		pterm.Println()
		pterm.Println(a.Description)
		pterm.Println()
	}

	// Footer with activity ID
	pterm.Println(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280")).
		Render(fmt.Sprintf("Activity ID: %d", a.ID)))
	pterm.Println()
}
