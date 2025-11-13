package footer

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// Glimmer color palette - light theme with off-white background
var (
	// Primary colors - darker for visibility on white
	glimmerOrange = lipgloss.Color("#EA580C")

	// UI colors - light theme with soft off-white
	glimmerFg     = lipgloss.Color("#1F2937")
	glimmerBorder = lipgloss.Color("#18191bff")
	glimmerAccent = lipgloss.Color("#8B5CF6")
)

var mainBg = lipgloss.NewStyle().Background(lipgloss.Color("#e7a8a8ff"))

// Model represents the state of a modal dialog.
type Model struct {
	Width      int
	Height     int
	screenName string
	keys       []LeftFooterDescription
}

// New creates a new modal model.
func New(screenName string, keys []LeftFooterDescription, width int) Model {
	return Model{
		Width:      width,
		Height:     15,
		screenName: screenName,
		keys:       keys,
	}
}

type LeftFooterDescription struct {
	Key         string
	Description string
}

// renderFooter renders the footer with keybindings and status.
func (m Model) Render() string {
	statusStyle := lipgloss.NewStyle().
		Foreground(glimmerAccent).
		Bold(true).
		Inherit(mainBg)

	keyStyle := lipgloss.NewStyle().
		Foreground(glimmerOrange).
		Bold(true).
		Inherit(mainBg)

	descValStyle := lipgloss.NewStyle().
		Foreground(glimmerFg).
		Inherit(mainBg)

	leftPart := statusStyle.Render(fmt.Sprintf("%s [%s]", "SCREEN:", m.screenName))

	styled_keys := []string{}
	for _, k := range m.keys {
		styled_key := keyStyle.Render(k.Key+" ") + descValStyle.Render(k.Description+" ")
		styled_keys = append(styled_keys, styled_key)
	}

	rightPart := lipgloss.JoinHorizontal(lipgloss.Left, styled_keys...)

	footerStyle := lipgloss.NewStyle().
		Width(m.Width-2).
		BorderStyle(lipgloss.ThickBorder()).
		BorderTop(true).
		BorderForeground(glimmerBorder).
		Padding(0, 2).
		Inherit(mainBg)

	// Space between left and right
	spacer := lipgloss.NewStyle().Inherit(mainBg).Width(m.Width - lipgloss.Width(leftPart) - lipgloss.Width(rightPart) - 8).Render("")

	content := lipgloss.JoinHorizontal(lipgloss.Left, leftPart, spacer, rightPart)

	place := lipgloss.Place(m.Width-8, 1, lipgloss.Center, lipgloss.Center, content)

	return footerStyle.Render(place)
}
