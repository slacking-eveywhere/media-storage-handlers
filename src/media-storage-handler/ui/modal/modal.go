// Package modal provides modal dialog components for user interaction.
package modal

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// ButtonType represents which button is focused in the modal.
type ButtonType int

const (
	ButtonCancel ButtonType = iota
	ButtonDelete
	ButtonCreate
)

// Model represents the state of a modal dialog.
type Model struct {
	Title         string
	NameInput     string
	PathInput     string
	FocusedInput  int // 0 = name, 1 = path, 2 = buttons
	FocusedButton ButtonType
	Width         int
	Height        int
}

// New creates a new modal model.
func New(title string) Model {
	return Model{
		Title:         title,
		NameInput:     "",
		PathInput:     "",
		FocusedInput:  0,
		FocusedButton: ButtonCreate,
		Width:         60,
		Height:        15,
	}
}

// Render renders the modal dialog.
func (m Model) Render(glimmerColors map[string]lipgloss.Color) string {
	// Colors
	borderColor := glimmerColors["pink"]
	titleColor := glimmerColors["purple"]
	labelColor := glimmerColors["blue"]
	inputColor := lipgloss.Color("#1F2937") // Dark text for input
	inputBorderColor := glimmerColors["blue"]
	buttonColor := glimmerColors["green"]
	buttonFocusColor := glimmerColors["orange"]

	// Title
	titleStyle := lipgloss.NewStyle().
		Foreground(titleColor).
		Bold(true).
		Align(lipgloss.Center).
		Width(m.Width - 4)

	title := titleStyle.Render(m.Title)

	// Input fields
	labelStyle := lipgloss.NewStyle().
		Foreground(labelColor).
		Bold(true)

	inputStyle := lipgloss.NewStyle().
		Foreground(inputColor).
		Width(m.Width - 14).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(inputBorderColor)

	inputStyleFocused := inputStyle.Copy().
		BorderForeground(borderColor).
		Bold(true)

	nameLabel := labelStyle.Render("Name:")
	nameInputStr := m.NameInput
	if nameInputStr == "" {
		nameInputStr = "Enter profile name..."
	}
	var nameField string
	if m.FocusedInput == 0 {
		nameField = inputStyleFocused.Render(nameInputStr + "█")
	} else {
		nameField = inputStyle.Render(nameInputStr)
	}
	nameRow := fmt.Sprintf("%s %s", nameLabel, nameField)

	pathLabel := labelStyle.Render("Path:")
	pathInputStr := m.PathInput
	if pathInputStr == "" {
		pathInputStr = "Enter root path..."
	}
	var pathField string
	if m.FocusedInput == 1 {
		pathField = inputStyleFocused.Render(pathInputStr + "█")
	} else {
		pathField = inputStyle.Render(pathInputStr)
	}
	pathRow := fmt.Sprintf("%s %s", pathLabel, pathField)

	// Buttons
	buttonBaseStyle := lipgloss.NewStyle().
		Padding(0, 2).
		MarginRight(2).
		BorderStyle(lipgloss.RoundedBorder())

	var cancelBtn, deleteBtn, createBtn string

	if m.FocusedInput == 2 {
		if m.FocusedButton == ButtonCancel {
			cancelBtn = buttonBaseStyle.Copy().
				Foreground(buttonFocusColor).
				BorderForeground(buttonFocusColor).
				Bold(true).
				Render("[ Cancel ]")
		} else {
			cancelBtn = buttonBaseStyle.Copy().
				Foreground(buttonColor).
				BorderForeground(buttonColor).
				Render("Cancel")
		}

		if m.FocusedButton == ButtonDelete {
			deleteBtn = buttonBaseStyle.Copy().
				Foreground(buttonFocusColor).
				BorderForeground(buttonFocusColor).
				Bold(true).
				Render("[ Delete ]")
		} else {
			deleteBtn = buttonBaseStyle.Copy().
				Foreground(buttonColor).
				BorderForeground(buttonColor).
				Render("Delete")
		}

		if m.FocusedButton == ButtonCreate {
			createBtn = buttonBaseStyle.Copy().
				Foreground(buttonFocusColor).
				BorderForeground(buttonFocusColor).
				Bold(true).
				Render("[ Create ]")
		} else {
			createBtn = buttonBaseStyle.Copy().
				Foreground(buttonColor).
				BorderForeground(buttonColor).
				Render("Create")
		}
	} else {
		cancelBtn = buttonBaseStyle.Copy().
			Foreground(buttonColor).
			BorderForeground(buttonColor).
			Render("Cancel")
		deleteBtn = buttonBaseStyle.Copy().
			Foreground(buttonColor).
			BorderForeground(buttonColor).
			Render("Delete")
		createBtn = buttonBaseStyle.Copy().
			Foreground(buttonColor).
			BorderForeground(buttonColor).
			Render("Create")
	}

	buttons := lipgloss.JoinHorizontal(lipgloss.Left, cancelBtn, deleteBtn, createBtn)
	buttonsRow := lipgloss.NewStyle().
		Width(m.Width - 4).
		Align(lipgloss.Center).
		Render(buttons)

	// Assemble modal content
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		nameRow,
		"",
		pathRow,
		"",
		"",
		buttonsRow,
	)

	// Modal box
	modalStyle := lipgloss.NewStyle().
		Width(m.Width).
		BorderStyle(lipgloss.DoubleBorder()).
		BorderForeground(borderColor).
		Padding(1, 2).
		Align(lipgloss.Center)

	return modalStyle.Render(content)
}
