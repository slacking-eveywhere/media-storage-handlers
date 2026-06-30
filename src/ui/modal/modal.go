// Package modal provides modal dialog components for user interaction.
package modal

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
	"github.com/slacking-eveywhere/media-storage-handler/ui/colors"
)

// ButtonType represents which button is focused in the modal.
type ButtonType int

const (
	ButtonCancel ButtonType = iota
	ButtonDelete
	ButtonCreate
)

// Focus zones, cycled with TAB.
const (
	FocusName int = iota
	FocusPath
	FocusType
	FocusButtons
)

// MaxSuggestions caps how many path suggestions are offered at once.
const MaxSuggestions = 5

// Fixed geometry. The body always occupies the same number of rows so the box
// never resizes as the suggestion list or type selector changes:
//
//	left column = name label(1) + name field(3) + gap(1) +
//	              path label(1) + path field(3) + suggestions(MaxSuggestions+1)
//	body        = title(1) + gap(1) + columns(leftHeight) + gap(1) + buttons(3)
const (
	fieldHeight   = 3
	leftHeight    = 1 + fieldHeight + 1 + 1 + fieldHeight + (MaxSuggestions + 1)
	contentHeight = 1 + 1 + leftHeight + 1 + 3
)

// TypeOption is one selectable media TYPE in the right-hand selector.
type TypeOption struct {
	Type  media.Type
	Label string
}

// Model represents the state of the add/edit folder modal.
type Model struct {
	Title         string
	NameInput     string
	PathInput     string
	FocusedInput  int // FocusName | FocusPath | FocusType | FocusButtons
	FocusedButton ButtonType

	// Types lists the selectable media types; TypeIndex is the chosen one.
	Types     []TypeOption
	TypeIndex int

	// Suggestions holds up to MaxSuggestions candidate paths for the path
	// field; SelectedSuggestion indexes the highlighted one, or -1 for none.
	Suggestions        []string
	SelectedSuggestion int

	Width int
}

// New creates a modal with the given title, type options and pre-selected type.
func New(title string, opts []TypeOption, selected media.Type) Model {
	idx := 0
	for i, o := range opts {
		if o.Type == selected {
			idx = i
		}
	}
	return Model{
		Title:              title,
		Types:              opts,
		TypeIndex:          idx,
		FocusedInput:       FocusName,
		FocusedButton:      ButtonCreate,
		SelectedSuggestion: -1,
		Width:              78,
	}
}

// SelectedType returns the media TYPE currently chosen in the selector.
func (m Model) SelectedType() media.Type {
	if m.TypeIndex >= 0 && m.TypeIndex < len(m.Types) {
		return m.Types[m.TypeIndex].Type
	}
	return media.Document
}

// Render draws the modal on the terminal's own background (no opaque fills) so
// it stays consistent with the rest of the TUI, at a fixed height.
func (m Model) Render() string {
	inner := m.Width - 4 // content area inside the modal padding

	title := lipgloss.NewStyle().
		Foreground(colors.Purple).
		Bold(true).
		Align(lipgloss.Center).
		Width(inner).
		Render(m.Title)

	const gap = 2
	leftWidth := inner * 2 / 3
	rightWidth := inner - leftWidth - gap

	left := lipgloss.NewStyle().Width(leftWidth).Render(m.leftColumn(leftWidth))
	right := lipgloss.NewStyle().Width(rightWidth).Render(m.rightColumn())
	columns := lipgloss.JoinHorizontal(lipgloss.Top, left, "  ", right)

	content := lipgloss.JoinVertical(lipgloss.Left, title, "", columns, "", m.buttons(inner))

	return lipgloss.NewStyle().
		Width(m.Width).
		Height(contentHeight).
		BorderStyle(lipgloss.ThickBorder()).
		BorderForeground(colors.Pink).
		Padding(1, 2).
		Render(content)
}

// leftColumn renders the name and path inputs plus the suggestion list.
func (m Model) leftColumn(width int) string {
	label := lipgloss.NewStyle().Foreground(colors.Blue).Bold(true)
	rows := []string{
		label.Render("Name:"),
		m.field(m.NameInput, "Enter a name…", width, m.FocusedInput == FocusName),
		"",
		label.Render("Path:"),
		m.field(m.PathInput, "Enter a path…", width, m.FocusedInput == FocusPath),
		m.suggestionsBlock(width),
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// rightColumn renders the radio-style type selector (exactly one selected).
func (m Model) rightColumn() string {
	label := lipgloss.NewStyle().Foreground(colors.Blue).Bold(true)
	rows := []string{label.Render("Type:")}
	for i, o := range m.Types {
		rows = append(rows, m.radio(o.Label, i == m.TypeIndex, m.FocusedInput == FocusType))
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// radio renders one type option. The selected option is always marked; when the
// selector is focused the selected option is highlighted.
func (m Model) radio(label string, selected, focused bool) string {
	mark := "○"
	style := lipgloss.NewStyle().Foreground(colors.Foreground)
	if selected {
		mark = "●"
		style = style.Foreground(colors.Green)
		if focused {
			style = style.Foreground(colors.Orange).Bold(true)
		}
	} else if focused {
		style = style.Foreground(colors.Subtext)
	}
	return style.Render(mark + " " + label)
}

// field renders a single bordered text input of the given outer width.
func (m Model) field(value, placeholder string, width int, focused bool) string {
	style := lipgloss.NewStyle().
		Width(width-4).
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
	return style.Render(truncateTail(text, width-4))
}

// suggestionsBlock renders the path suggestion list. It always occupies exactly
// MaxSuggestions+1 rows (a hint line plus one row per slot), so the modal keeps
// a constant height regardless of how many suggestions are available.
func (m Model) suggestionsBlock(width int) string {
	active := m.FocusedInput == FocusPath && len(m.Suggestions) > 0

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
		lines = append(lines, cursor+style.Render(truncateTail(m.Suggestions[i], width-3)))
	}
	return lipgloss.NewStyle().Width(width).Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

// truncateTail shortens s to at most max runes, keeping the meaningful tail and
// prefixing an ellipsis, so a long value can never wrap and change the height.
func truncateTail(s string, max int) string {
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
	onButtons := m.FocusedInput == FocusButtons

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
