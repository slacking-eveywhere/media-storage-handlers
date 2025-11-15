package footer

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/slacking-eveywhere/media-storage-handler/ui/colors"
)

// Model represents the state of a modal dialog.
type Model struct {
	Width      int
	screenName string
	keys       []LeftFooterDescription
}

// New creates a new modal model.
func New(screenName string, keys []LeftFooterDescription, width int) Model {
	return Model{
		Width:      width,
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
	m.Width -= 1 // Adjust for border

	statusStyle := lipgloss.NewStyle().
		Foreground(colors.Accent).
		Bold(true).
		Inherit(lipgloss.NewStyle().Background(colors.Background))

	keyStyle := lipgloss.NewStyle().
		Foreground(colors.Orange).
		Bold(true).
		Inherit(lipgloss.NewStyle().Background(colors.Background))

	descValStyle := lipgloss.NewStyle().
		Foreground(colors.Foreground).
		Inherit(lipgloss.NewStyle().Background(colors.Background))

	leftPart := statusStyle.Render(fmt.Sprintf("%s [%s]", "SCREEN:", m.screenName))

	styled_keys := []string{}
	for _, k := range m.keys {
		styled_key := keyStyle.Render(k.Key+" ") + descValStyle.Render(k.Description+" | ")
		styled_keys = append(styled_keys, styled_key)
	}

	rightPart := lipgloss.JoinHorizontal(lipgloss.Left, styled_keys...)

	footerStyle := lipgloss.NewStyle().
		Width(m.Width).
		Inherit(lipgloss.NewStyle().Background(colors.Background))

	// Space between left and right
	spacer := lipgloss.NewStyle().
		Inherit(lipgloss.NewStyle().Background(colors.Background)).
		Width(m.Width - lipgloss.Width(leftPart) - lipgloss.Width(rightPart)).Render("")

	content := lipgloss.JoinHorizontal(lipgloss.Left, leftPart, spacer, rightPart)

	return footerStyle.Render(content)
}
