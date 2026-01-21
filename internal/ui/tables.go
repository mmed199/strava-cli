package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/pterm/pterm"

	"strava-cli/internal/stats"
)

var (
	// Header style for pterm
	headerStyle = pterm.NewStyle(pterm.FgLightWhite, pterm.Bold)
)

// RenderStats renders the full stats output
func RenderStats(s *stats.PeriodStats) {
	// Title
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FC4C02")).
		Render("🏃 Running Stats - " + s.PeriodName)

	dateRange := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280")).
		Render(stats.FormatDateRange(s.StartDate, s.EndDate))

	pterm.Println()
	pterm.Println(title)
	pterm.Println(dateRange)
	pterm.Println()

	if s.TotalRuns == 0 {
		pterm.Warning.Println("No runs found for this period")
		return
	}

	// Summary table
	renderSummaryTable(s)

	// Best performances (only if more than 1 run)
	if s.TotalRuns > 1 {
		renderBestPerformances(s)
	}

	// Daily breakdown (only for week/month views with multiple days)
	if len(s.DailyBreakdown) > 1 && len(s.DailyBreakdown) <= 31 {
		renderDailyBreakdown(s)
	}
}

func renderSummaryTable(s *stats.PeriodStats) {
	sectionTitle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#3B82F6")).
		Render("📊 Summary")

	pterm.Println(sectionTitle)
	pterm.Println()

	// Build table data
	data := [][]string{
		{"Runs", pterm.Sprintf("%d", s.TotalRuns)},
		{"Distance", stats.FormatDistance(s.TotalDistance)},
		{"Time", stats.FormatDuration(s.TotalTime)},
		{"Avg Pace", stats.FormatPace(s.AvgPace)},
		{"Elevation", stats.FormatElevation(s.TotalElevation)},
	}

	if s.AvgHeartrate > 0 {
		data = append(data, []string{"Avg Heart Rate", pterm.Sprintf("%.0f bpm", s.AvgHeartrate)})
	}

	if s.TotalCalories > 0 {
		data = append(data, []string{"Calories", pterm.Sprintf("%.0f kcal", s.TotalCalories)})
	}

	// Render with pterm
	table := pterm.TableData{{"Metric", "Value"}}
	for _, row := range data {
		table = append(table, row)
	}

	pterm.DefaultTable.
		WithHasHeader(true).
		WithBoxed(true).
		WithHeaderStyle(headerStyle).
		WithData(table).
		Render()

	pterm.Println()
}

func renderBestPerformances(s *stats.PeriodStats) {
	sectionTitle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#F59E0B")).
		Render("🔥 Best Performances")

	pterm.Println(sectionTitle)
	pterm.Println()

	data := pterm.TableData{
		{"Category", "Value", "Date"},
	}

	if s.LongestRun > 0 {
		data = append(data, []string{
			"Longest Run",
			stats.FormatDistance(s.LongestRun),
			s.LongestRunDate.Format("Jan 2 (Mon)"),
		})
	}

	if s.BestPace > 0 {
		data = append(data, []string{
			"Fastest Pace",
			stats.FormatPace(s.BestPace),
			s.FastestRunDate.Format("Jan 2 (Mon)"),
		})
	}

	pterm.DefaultTable.
		WithHasHeader(true).
		WithBoxed(true).
		WithHeaderStyle(headerStyle).
		WithData(data).
		Render()

	pterm.Println()
}

func renderDailyBreakdown(s *stats.PeriodStats) {
	sectionTitle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#22C55E")).
		Render("📅 Daily Breakdown")

	pterm.Println(sectionTitle)
	pterm.Println()

	data := pterm.TableData{
		{"Day", "Date", "Distance", "Duration", "Pace", "Elevation"},
	}

	for _, day := range s.DailyBreakdown {
		if day.Distance > 0 {
			data = append(data, []string{
				day.DayName,
				day.Date.Format("Jan 2"),
				stats.FormatDistance(day.Distance),
				stats.FormatDuration(day.Time),
				stats.FormatPace(day.Pace),
				stats.FormatElevation(day.Elevation),
			})
		} else {
			data = append(data, []string{
				day.DayName,
				day.Date.Format("Jan 2"),
				pterm.Gray("-"),
				pterm.Gray("-"),
				pterm.Gray("-"),
				pterm.Gray("-"),
			})
		}
	}

	pterm.DefaultTable.
		WithHasHeader(true).
		WithBoxed(true).
		WithHeaderStyle(headerStyle).
		WithData(data).
		Render()

	pterm.Println()
}

// RenderSimpleStats renders a minimal stats view
func RenderSimpleStats(s *stats.PeriodStats) {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FC4C02")).
		Render("🏃 " + s.PeriodName)

	pterm.Println()
	pterm.Println(title)
	pterm.Println()

	if s.TotalRuns == 0 {
		pterm.Warning.Println("No runs found")
		return
	}

	data := pterm.TableData{
		{"Metric", "Value"},
		{"Runs", pterm.Sprintf("%d", s.TotalRuns)},
		{"Distance", stats.FormatDistance(s.TotalDistance)},
		{"Time", stats.FormatDuration(s.TotalTime)},
	}

	pterm.DefaultTable.
		WithHasHeader(true).
		WithBoxed(true).
		WithHeaderStyle(headerStyle).
		WithData(data).
		Render()

	pterm.Println()
}

// RenderMetricOnly renders a single metric
func RenderMetricOnly(s *stats.PeriodStats, metric string) {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FC4C02")).
		Render("🏃 " + s.PeriodName + " - " + metric)

	pterm.Println()
	pterm.Println(title)
	pterm.Println()

	if s.TotalRuns == 0 {
		pterm.Warning.Println("No runs found")
		return
	}

	var data pterm.TableData

	switch metric {
	case "pace":
		data = pterm.TableData{
			{"Metric", "Value"},
			{"Avg Pace", stats.FormatPace(s.AvgPace)},
			{"Best Pace", stats.FormatPace(s.BestPace)},
		}
	case "distance":
		data = pterm.TableData{
			{"Metric", "Value"},
			{"Total Distance", stats.FormatDistance(s.TotalDistance)},
			{"Longest Run", stats.FormatDistance(s.LongestRun)},
			{"Avg per Run", stats.FormatDistance(s.TotalDistance / float64(s.TotalRuns))},
		}
	case "elevation":
		data = pterm.TableData{
			{"Metric", "Value"},
			{"Total Elevation", stats.FormatElevation(s.TotalElevation)},
			{"Avg per Run", stats.FormatElevation(s.TotalElevation / float64(s.TotalRuns))},
		}
	case "time":
		data = pterm.TableData{
			{"Metric", "Value"},
			{"Total Time", stats.FormatDuration(s.TotalTime)},
			{"Avg per Run", stats.FormatDuration(s.TotalTime / s.TotalRuns)},
		}
	default:
		pterm.Error.Println("Unknown metric: " + metric)
		return
	}

	pterm.DefaultTable.
		WithHasHeader(true).
		WithBoxed(true).
		WithHeaderStyle(headerStyle).
		WithData(data).
		Render()

	pterm.Println()
}

// ShowSpinner shows a loading spinner
func ShowSpinner(message string) (*pterm.SpinnerPrinter, error) {
	return pterm.DefaultSpinner.
		WithRemoveWhenDone(true).
		Start(message)
}
