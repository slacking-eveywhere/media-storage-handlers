// Package colors centralises the TUI palette. It uses the Catppuccin Mocha
// theme so text stays legible on a dark terminal background.
package colors

import "github.com/charmbracelet/lipgloss"

// Catppuccin Mocha accents.
var (
	Purple = lipgloss.Color("#cba6f7") // Mauve
	Pink   = lipgloss.Color("#f5c2e7") // Pink
	Blue   = lipgloss.Color("#89b4fa") // Blue
	Green  = lipgloss.Color("#a6e3a1") // Green
	Yellow = lipgloss.Color("#f9e2af") // Yellow
	Orange = lipgloss.Color("#fab387") // Peach
	Red    = lipgloss.Color("#f38ba8") // Red
)

// UI roles.
var (
	// Background is left empty so the terminal's own dark background shows
	// through; the Mocha base is provided for callers that want it explicit.
	Background      = lipgloss.Color("")
	BackgroundLight = lipgloss.Color("#313244") // Surface0
	Base            = lipgloss.Color("#1e1e2e") // Mocha base
	Foreground      = lipgloss.Color("#cdd6f4") // Text
	Subtext         = lipgloss.Color("#a6adc8") // Subtext0
	Border          = lipgloss.Color("#585b70") // Surface2
	BorderFocus     = lipgloss.Color("#cba6f7") // Mauve
	Accent          = lipgloss.Color("#b4befe") // Lavender
)

// GetColorMap returns a map of color names to lipgloss.Color for dynamic usage.
func GetColorMap() map[string]lipgloss.Color {
	return map[string]lipgloss.Color{
		"purple": Purple,
		"pink":   Pink,
		"blue":   Blue,
		"green":  Green,
		"yellow": Yellow,
		"orange": Orange,
		"red":    Red,

		"background":      Background,
		"backgroundLight": BackgroundLight,
		"base":            Base,
		"foreground":      Foreground,
		"subtext":         Subtext,
		"border":          Border,
		"borderFocus":     BorderFocus,
		"accent":          Accent,
	}
}
