package textInput

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	Renderer *lipgloss.Renderer
	Input    textinput.Model
	ErrorMsg string
	TxtStyle lipgloss.Style
	Value    string
}

// func (m Model) Init() tea.Cmd { return nil }

// func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
// 	var cmd tea.Cmd

// 	switch msg := msg.(type) {
// 	case tea.KeyMsg:

// 	default:
// 		m.Input.Update(msg)
// 	}

// 	m.Input, cmd = m.Input.Update(msg)
// 	return m, cmd
// }

func (m *Model) Render() string {
	return fmt.Sprintf(
		"What’s your favorite Pokémon?\n\n%s\n\n%s",
		m.Input.View()+"\n"+m.TxtStyle.Render(m.ErrorMsg),
		"(esc to quit)",
	) + "\n"
}

func (m *Model) Focus() {
	m.Input.Focus()
}

func (m *Model) Blur() {
	m.Input.Blur()
}

func (m *Model) HandleUpdate(msg tea.Msg) (Model, tea.Cmd) {
	m.Input.CursorEnd()

	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		// case slices.Contains(common.Hotkeys.ConfirmTyping, msg.String()):
		// 	action = m.handleConfirm(cwdLocation)
		// case slices.Contains(common.Hotkeys.CancelTyping, msg.String()):
		// 	m.Close()
		default:
			cmd = m.handleNormalKeyInput(msg)
		}
	default:
		// Non keypress updates like Cursor Blink
		m.Input, cmd = m.Input.Update(msg)
	}
	return *m, cmd
}

func (m *Model) handleNormalKeyInput(msg tea.KeyMsg) tea.Cmd {
	var cmd tea.Cmd
	switch {
	// case m.textInput.Value() == "" && msg.String() == m.spfPromptHotkey:
	// 	m.setShellMode(false)
	// case m.textInput.Value() == "" && msg.String() == m.shellPromptHotkey:
	// 	m.setShellMode(true)
	default:
		m.Input, cmd = m.Input.Update(msg)
	}
	return cmd
}

func InputHandler(renderer *lipgloss.Renderer, defaultValue string) Model {
	i := textinput.New()
	i.Placeholder = "Enter path..."
	i.Focus()
	i.CharLimit = 200
	i.Width = 50

	i.SetValue(defaultValue)

	m := Model{
		Renderer: renderer,
		Value:    defaultValue,
		Input:    i,
		TxtStyle: renderer.NewStyle().Foreground(lipgloss.Color("10")),
	}

	return m
}
