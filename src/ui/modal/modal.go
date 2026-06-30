// Package modal provides modal dialog components for user interaction.
package modal

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/slacking-eveywhere/media-storage-handler/ui/colors"
)

// ButtonType represents which button is focused in the modal.
type ButtonType int

const (
	ButtonCancel ButtonType = iota
	ButtonDelete
	ButtonCreate
)

// MaxSuggestions caps how many path suggestions are offered at once.
const MaxSuggestions = 5

// contentHeight is the fixed number of text rows the modal body always
// occupies, so the box never resizes as the suggestion list changes length:
//
//	title(1) + gap(1) + name label(1) + name field(3) + gap(1) +
//	path label(1) + path field(3) + suggestions(MaxSuggestions+1) +
//	gap(1) + buttons(3)
const contentHeight = 1 + 1 + 1 + 3 + 1 + 1 + 3 + (MaxSuggestions + 1) + 1 + 3

// Model represents the state of a modal dialog.
type Model struct {
	Title         string
	NameInput     string
	PathInput     string
	FocusedInput  int // 0 = name, 1 = path, 2 = buttons
	FocusedButton ButtonType

	// Suggestions holds up to MaxSuggestions candidate paths for the path
	// field; SelectedSuggestion indexes the highlighted one, or -1 for none.
	Suggestions        []string
	SelectedSuggestion int

	Width int
}

// New creates a new modal model.
func New(title string) Model {
	return Model{
		Title:              title,
		FocusedInput:       0,
		FocusedButton:      ButtonCreate,
		SelectedSuggestion: -1,
		Width:              64,
	}
}

// Render renders the modal dialog. It draws on the terminal's own dark
// background (no opaque fills) so it stays consistent with the rest of the TUI.
func (m Model) Render() string {
	inner := m.Width - 4 // content area inside the modal padding

	title := lipgloss.NewStyle().
		Foreground(colors.Purple).
		Bold(true).
		Align(lipgloss.Center).
		Width(inner).
		Render(m.Title)

	label := lipgloss.NewStyle().Foreground(colors.Blue).Bold(true)

	rows := []string{
		title,
		"",
		label.Render("Name:"),
		m.field(m.NameInput, "Enter a name…", inner, m.FocusedInput == 0),
		"",
		label.Render("Path:"),
		m.field(m.PathInput, "Enter a path…", inner, m.FocusedInput == 1),
		m.suggestionsBlock(inner),
		"",
		m.buttons(inner),
	}

	content := lipgloss.JoinVertical(lipgloss.Left, rows...)

	return lipgloss.NewStyle().
		Width(m.Width).
		Height(contentHeight).
		BorderStyle(lipgloss.ThickBorder()).
		BorderForeground(colors.Pink).
		Padding(1, 2).
		Render(content)
}

// field renders a single bordered text input.
func (m Model) field(value, placeholder string, inner int, focused bool) string {
	style := lipgloss.NewStyle().
		Width(inner-2).
		Padding(0, 1).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(colors.Border).
		Foreground(colors.Foreground)

	text := value
	switch {
	case focused:
		style = style.BorderForeground(colors.Pink)
		text = value + "█"
	case value == "":
		style = style.Foreground(colors.Subtext)
		text = placeholder
	}
	return style.Render(text)
}

// suggestionsBlock renders the path suggestion list. It always occupies exactly
// MaxSuggestions+1 rows (one hint line plus one row per slot), padding with
// blank lines, so the modal keeps a constant height regardless of how many
// suggestions are available or whether the path field is focused.
func (m Model) suggestionsBlock(inner int) string {
	active := m.FocusedInput == 1 && len(m.Suggestions) > 0

	lines := make([]string, 0, MaxSuggestions+1)
	if active {
		lines = append(lines, lipgloss.NewStyle().Foreground(colors.Subtext).Render("↑/↓ select · enter to use"))
	} else {
		lines = append(lines, "")
	}

	for i := 0; i < MaxSuggestions; i++ {
		if !active || i >= len(m.Suggestions) {
			lines = append(lines, "")
			continue
		}
		cursor := "  "
		style := lipgloss.NewStyle().Foreground(colors.Foreground)
		if i == m.SelectedSuggestion {
			cursor = "▶ "
			style = style.Foreground(colors.Yellow).Bold(true)
		}
		lines = append(lines, cursor+style.Render(truncatePath(m.Suggestions[i], inner-3)))
	}
	return lipgloss.NewStyle().Width(inner).Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

// truncatePath shortens a path to at most max runes, keeping the more
// meaningful tail and prefixing an ellipsis, so a long suggestion can never
// wrap onto a second row and change the modal height.
func truncatePath(s string, max int) string {
	if max < 1 {
		max = 1
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max == 1 {
		return string(r[len(r)-1:])
	}
	return "…" + string(r[len(r)-(max-1):])
}

// buttons renders the Cancel / Delete / Create row.
func (m Model) buttons(inner int) string {
	onButtons := m.FocusedInput == 2

	cancel := m.button("Cancel", onButtons && m.FocusedButton == ButtonCancel)
	del := m.button("Delete", onButtons && m.FocusedButton == ButtonDelete)
	create := m.button("Create", onButtons && m.FocusedButton == ButtonCreate)

	row := lipgloss.JoinHorizontal(lipgloss.Top, cancel, del, create)
	return lipgloss.NewStyle().Width(inner).Align(lipgloss.Center).Render(row)
}

func (m Model) button(text string, focused bool) string {
	style := lipgloss.NewStyle().
		Padding(0, 2).
		MarginRight(2).
		BorderStyle(lipgloss.RoundedBorder())

	if focused {
		return style.
			Foreground(colors.Orange).
			BorderForeground(colors.Orange).
			Bold(true).
			Render("[ " + text + " ]")
	}
	return style.
		Foreground(colors.Green).
		BorderForeground(colors.Green).
		Render(text)
}
