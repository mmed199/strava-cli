package ui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors
	PrimaryColor = lipgloss.Color("#FC4C02") // Strava orange
	SuccessColor = lipgloss.Color("#22C55E") // Green
	ErrorColor   = lipgloss.Color("#EF4444") // Red
	WarningColor = lipgloss.Color("#F59E0B") // Yellow
	MutedColor   = lipgloss.Color("#6B7280") // Gray
	AccentColor  = lipgloss.Color("#3B82F6") // Blue

	// App name style
	AppNameStyle = lipgloss.NewStyle()

	// Text styles
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(PrimaryColor)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(MutedColor)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(SuccessColor)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ErrorColor)

	WarningStyle = lipgloss.NewStyle().
			Foreground(WarningColor)

	BoldStyle = lipgloss.NewStyle().
			Bold(true)

	MutedStyle = lipgloss.NewStyle().
			Foreground(MutedColor)

	// Box styles
	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(PrimaryColor).
			Padding(1, 2)

	// Info box for tips and information
	InfoBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(AccentColor).
			Padding(0, 1)
)

// Success formats a success message
func Success(msg string) string {
	return SuccessStyle.Render("✓ " + msg)
}

// Error formats an error message
func Error(msg string) string {
	return ErrorStyle.Render("✗ " + msg)
}

// Warning formats a warning message
func Warning(msg string) string {
	return WarningStyle.Render("⚠ " + msg)
}

// Info formats an info message
func Info(msg string) string {
	return lipgloss.NewStyle().Foreground(AccentColor).Render("ℹ " + msg)
}

// Title formats a title
func Title(msg string) string {
	return TitleStyle.Render(msg)
}

// Muted formats muted/secondary text
func Muted(msg string) string {
	return MutedStyle.Render(msg)
}

// Bold formats bold text
func Bold(msg string) string {
	return BoldStyle.Render(msg)
}
