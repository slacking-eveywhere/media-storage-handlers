// Package colors provides centralized color definitions for the TUI application.
package colors

import "github.com/charmbracelet/lipgloss"

// Primary colors - darker shades for visibility on light backgrounds
var (
	Purple = lipgloss.Color("#7C3AED")
	Pink   = lipgloss.Color("#EC4899")
	Blue   = lipgloss.Color("#0891B2")
	Green  = lipgloss.Color("#059669")
	Yellow = lipgloss.Color("#D97706")
	Orange = lipgloss.Color("#EA580C")
)

// UI colors - light theme with soft off-white background
var (
	// Background      = lipgloss.Color("#fffdf5ff") // Soft off-white
	// BackgroundLight = lipgloss.Color("#FFFFFF")   // Pure white for contrast
	Background      = lipgloss.Color("")
	BackgroundLight = lipgloss.Color("")
	Foreground      = lipgloss.Color("#1F2937")   // Dark gray text
	Border          = lipgloss.Color("#4ce98dff") // Medium gray borders
	Accent          = lipgloss.Color("#8B5CF6")   // Purple accent
)

// GetColorMap returns a map of color names to lipgloss.Color for dynamic usage.
// Useful for passing colors to components that need named color access.
func GetColorMap() map[string]lipgloss.Color {
	return map[string]lipgloss.Color{
		"purple": Purple,
		"pink":   Pink,
		"blue":   Blue,
		"green":  Green,
		"yellow": Yellow,
		"orange": Orange,

		"background":      Background,
		"backgroundLight": BackgroundLight,
		"foreground":      Foreground,
		"border":          Border,
		"accent":          Accent,
	}
}
