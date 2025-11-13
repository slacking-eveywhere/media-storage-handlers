// Package ui provides the terminal user interface components and interaction logic.
package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/slacking-eveywhere/media-storage-handler/models"
	"github.com/slacking-eveywhere/media-storage-handler/scanner"
	"github.com/slacking-eveywhere/media-storage-handler/ui/footer"
	"github.com/slacking-eveywhere/media-storage-handler/ui/modal"
)

// Glimmer color palette - light theme with off-white background
var (
	// Primary colors - darker for visibility on white
	glimmerPurple = lipgloss.Color("#7C3AED")
	glimmerPink   = lipgloss.Color("#EC4899")
	glimmerBlue   = lipgloss.Color("#0891B2")
	glimmerGreen  = lipgloss.Color("#059669")
	glimmerYellow = lipgloss.Color("#D97706")
	glimmerOrange = lipgloss.Color("#EA580C")

	// UI colors - light theme with soft off-white
	glimmerBg      = lipgloss.Color("#e7a8a8ff") // Soft off-white
	glimmerBgLight = lipgloss.Color("#413030ff") // Pure white for contrast
	glimmerFg      = lipgloss.Color("#1F2937")
	glimmerBorder  = lipgloss.Color("#18191bff")
	glimmerAccent  = lipgloss.Color("#8B5CF6")
)

var mainBg = lipgloss.NewStyle().Background(lipgloss.Color("#e7a8a8ff"))

// Pane represents which pane is currently focused.
type Pane int

const (
	PaneProfiles Pane = iota
	PaneFiles
	PaneDetails
)

// Model represents the main UI state.
type Model struct {
	width          int
	height         int
	focusedPane    Pane
	profiles       []models.Profile
	selected       int
	files          []models.FileInfo // Files in the selected profile
	selectedFile   int               // Selected file index
	ready          bool
	showModal      bool
	modal          modal.Model
	footer         footer.Model
	editingProfile int // Index of profile being edited, -1 for new profile
}

// New creates a new UI model with initial state.
func New() Model {
	return Model{
		focusedPane: PaneProfiles,
		profiles: []models.Profile{
			{Name: "📂 Movies Collection", RootPath: "/workdir/media-storage-handlers/tests/data_dir/films"},
			{Name: "📂 Series Collection", RootPath: "/workdir/media-storage-handlers/tests/data_dir/series"},
			{Name: "📂 Test Data", RootPath: "/workdir/media-storage-handlers/tests/data_dir"},
			{Name: "➕ Create New Profile...", RootPath: ""},
		},
		selected:       0,
		files:          []models.FileInfo{},
		selectedFile:   0,
		ready:          false,
		showModal:      false,
		editingProfile: -1,
	}
}

// Init initializes the model.
func (m Model) Init() tea.Cmd {
	// Load files for the initially selected profile
	m.loadFiles()
	return nil
}

// Update handles incoming messages and updates the model state.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		// If modal is shown, handle modal input
		if m.showModal {
			return m.handleModalInput(msg)
		}

		// Otherwise, handle normal navigation
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "tab":
			// Only cycle through panes if not in modal
			if !m.showModal {
				m.focusedPane = Pane((int(m.focusedPane) + 1) % 3)
			}
			return m, nil

		case "shift+tab":
			// Cycle backwards through panes
			if !m.showModal {
				m.focusedPane = Pane((int(m.focusedPane) + 2) % 3)
			}
			return m, nil

		case "up", "k":
			if m.focusedPane == PaneProfiles && m.selected > 0 {
				m.selected--
				m.loadFiles()
			} else if m.focusedPane == PaneFiles && m.selectedFile > 0 {
				m.selectedFile--
			}
			return m, nil

		case "down", "j":
			if m.focusedPane == PaneProfiles && m.selected < len(m.profiles)-1 {
				m.selected++
				m.loadFiles()
			} else if m.focusedPane == PaneFiles && m.selectedFile < len(m.files)-1 {
				m.selectedFile++
			}
			return m, nil

		case "enter", " ":
			// Handle different actions based on focused pane
			switch m.focusedPane {
			case PaneProfiles:
				// Open modal for profile editing
				m.showModal = true

				// Check if this is the "Create New Profile..." item (last one)
				if m.selected == len(m.profiles)-1 {
					m.modal = modal.New("Create New Profile")
					m.editingProfile = -1
				} else {
					// Editing existing profile
					m.modal = modal.New("Edit Profile")
					m.modal.NameInput = m.profiles[m.selected].Name
					m.modal.PathInput = m.profiles[m.selected].RootPath
					m.editingProfile = m.selected
				}
				return m, nil
			case PaneFiles:
				// Toggle expand/collapse for directories
				m.toggleDirectory()
				return m, nil
			}
		}
	}

	return m, nil
}

// handleModalInput handles keyboard input when the modal is open.
func (m Model) handleModalInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		// Close modal without saving
		m.showModal = false
		return m, nil

	case "tab":
		// Navigate between inputs and buttons
		m.modal.FocusedInput = (m.modal.FocusedInput + 1) % 3
		return m, nil

	case "shift+tab":
		// Navigate backwards
		m.modal.FocusedInput = (m.modal.FocusedInput + 2) % 3
		return m, nil

	case "left", "h":
		// Navigate between buttons
		if m.modal.FocusedInput == 2 {
			m.modal.FocusedButton = modal.ButtonType((int(m.modal.FocusedButton) + 2) % 3)
		}
		return m, nil

	case "right", "l":
		// Navigate between buttons
		if m.modal.FocusedInput == 2 {
			m.modal.FocusedButton = modal.ButtonType((int(m.modal.FocusedButton) + 1) % 3)
		}
		return m, nil

	case "enter":
		// Execute button action
		if m.modal.FocusedInput == 2 {
			switch m.modal.FocusedButton {
			case modal.ButtonCancel:
				// Close modal without saving
				m.showModal = false
				return m, nil

			case modal.ButtonDelete:
				// Delete the profile if editing an existing one (not "Create New Profile...")
				if m.editingProfile >= 0 && m.editingProfile < len(m.profiles)-1 {
					// Remove profile from list
					m.profiles = append(m.profiles[:m.editingProfile], m.profiles[m.editingProfile+1:]...)
					// Adjust selection if needed
					if m.selected >= len(m.profiles) {
						m.selected = len(m.profiles) - 1
					}
					if m.selected < 0 {
						m.selected = 0
					}
				}
				m.showModal = false
				return m, nil

			case modal.ButtonCreate:
				// Create new profile or update existing
				if m.modal.NameInput != "" && m.modal.PathInput != "" {
					newProfile := models.Profile{
						Name:     m.modal.NameInput,
						RootPath: m.modal.PathInput,
					}

					if m.editingProfile == -1 {
						// Insert before "Create New Profile..."
						insertPos := len(m.profiles) - 1
						m.profiles = append(m.profiles[:insertPos], append([]models.Profile{newProfile}, m.profiles[insertPos:]...)...)
					} else {
						// Update existing profile
						m.profiles[m.editingProfile] = newProfile
					}
				}
				m.showModal = false
				return m, nil
			}
		}
		return m, nil

	case "backspace":
		// Delete character from input
		if m.modal.FocusedInput == 0 && len(m.modal.NameInput) > 0 {
			m.modal.NameInput = m.modal.NameInput[:len(m.modal.NameInput)-1]
		} else if m.modal.FocusedInput == 1 && len(m.modal.PathInput) > 0 {
			m.modal.PathInput = m.modal.PathInput[:len(m.modal.PathInput)-1]
		}
		return m, nil

	default:
		// Add character to input
		if len(msg.String()) == 1 {
			if m.modal.FocusedInput == 0 {
				m.modal.NameInput += msg.String()
			} else if m.modal.FocusedInput == 1 {
				m.modal.PathInput += msg.String()
			}
		}
	}

	return m, nil
}

// loadFiles loads the files for the currently selected profile.
func (m *Model) loadFiles() {
	// Don't load files for "Create New Profile..." item
	if m.selected >= len(m.profiles)-1 || m.selected < 0 {
		m.files = []models.FileInfo{}
		m.selectedFile = 0
		return
	}

	profile := m.profiles[m.selected]
	if profile.RootPath == "" {
		m.files = []models.FileInfo{}
		m.selectedFile = 0
		return
	}

	files, err := scanner.ScanDirectory(profile.RootPath)
	if err != nil {
		// If we can't read the directory, clear the file list
		m.files = []models.FileInfo{}
		m.selectedFile = 0
		return
	}

	// Set depth to 0 for root level files
	for i := range files {
		files[i].Depth = 0
		files[i].Expanded = false
	}

	m.files = files
	m.selectedFile = 0
}

// toggleDirectory expands or collapses the selected directory.
func (m *Model) toggleDirectory() {
	if m.selectedFile < 0 || m.selectedFile >= len(m.files) {
		return
	}

	selectedFile := &m.files[m.selectedFile]

	// Only toggle if it's a directory
	if !selectedFile.IsDir {
		return
	}

	if selectedFile.Expanded {
		// Collapse: remove all children
		m.collapseDirectory(m.selectedFile)
	} else {
		// Expand: load and insert children
		m.expandDirectory(m.selectedFile)
	}
}

// expandDirectory loads and inserts children of a directory.
func (m *Model) expandDirectory(index int) {
	if index < 0 || index >= len(m.files) {
		return
	}

	dir := &m.files[index]
	if !dir.IsDir || dir.Expanded {
		return
	}

	// Load children
	children, err := scanner.ScanDirectory(dir.Path)
	if err != nil {
		return // Can't read directory
	}

	// Set depth for children
	childDepth := dir.Depth + 1
	for i := range children {
		children[i].Depth = childDepth
		children[i].Expanded = false
	}

	// Insert children after this directory
	m.files = append(
		m.files[:index+1],
		append(children, m.files[index+1:]...)...,
	)

	// Mark as expanded
	m.files[index].Expanded = true
}

// collapseDirectory removes all children of a directory.
func (m *Model) collapseDirectory(index int) {
	if index < 0 || index >= len(m.files) {
		return
	}

	dir := &m.files[index]
	if !dir.IsDir || !dir.Expanded {
		return
	}

	// Find and remove all children (items with greater depth that follow this directory)
	parentDepth := dir.Depth
	endIndex := index + 1

	for endIndex < len(m.files) && m.files[endIndex].Depth > parentDepth {
		endIndex++
	}

	// Remove children
	m.files = append(m.files[:index+1], m.files[endIndex:]...)

	// Mark as collapsed
	m.files[index].Expanded = false

	// Adjust selected file if needed
	if m.selectedFile >= endIndex {
		m.selectedFile -= (endIndex - index - 1)
	} else if m.selectedFile > index {
		m.selectedFile = index
	}
}

// View renders the UI.
func (m Model) View() string {
	if !m.ready {
		return "Initializing..."
	}

	// Calculate dimensions
	footerHeight := 4
	contentHeight := m.height - footerHeight

	// Render components
	profilePane := m.renderProfilePane(contentHeight)
	filePane := m.renderFilePane(contentHeight)
	detailPane := m.renderDetailPane(contentHeight)
	footer := m.renderFooter()

	// Layout: three columns with proportional widths
	pane1Width := m.width / 4
	pane2Width := m.width / 2
	pane3Width := m.width - pane1Width - pane2Width - 8

	// Style each pane
	profilePaneStyled := m.paneStyle(pane1Width, contentHeight, m.focusedPane == PaneProfiles).Render(profilePane)
	filePaneStyled := m.paneStyle(pane2Width, contentHeight, m.focusedPane == PaneFiles).Render(filePane)
	detailPaneStyled := m.paneStyle(pane3Width, contentHeight, m.focusedPane == PaneDetails).Render(detailPane)

	// Join horizontally
	content := lipgloss.JoinHorizontal(lipgloss.Top, profilePaneStyled, filePaneStyled, detailPaneStyled)

	// Join vertically with footer
	mainView := lipgloss.JoinVertical(lipgloss.Left, content, footer)

	// Place the view with background filling the space
	placedView := lipgloss.Place(m.width, m.height, lipgloss.Left, lipgloss.Top, mainView, lipgloss.WithWhitespaceBackground(glimmerBg))

	// If modal is shown, overlay it
	if m.showModal {
		colors := map[string]lipgloss.Color{
			"pink":   glimmerPink,
			"purple": glimmerPurple,
			"blue":   glimmerBlue,
			"yellow": glimmerYellow,
			"green":  glimmerGreen,
			"orange": glimmerOrange,
		}
		modalView := m.modal.Render(colors)

		// Place modal centered on the background view
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, modalView, lipgloss.WithWhitespaceBackground(glimmerBg))
	}

	return placedView
}

// paneStyle creates a style for a pane with optional focus highlighting.
func (m Model) paneStyle(width, height int, focused bool) lipgloss.Style {
	borderColor := glimmerBorder
	if focused {
		borderColor = glimmerPink
	}

	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		BorderStyle(lipgloss.ThickBorder()).
		BorderForeground(borderColor).
		Padding(1, 2)
}

// renderProfilePane renders the left pane with profile list.
func (m Model) renderProfilePane(height int) string {
	title := lipgloss.NewStyle().
		Foreground(glimmerPurple).
		Bold(true).
		Render("📁 PROFILES")

	// Debug info
	debugInfo := lipgloss.NewStyle().
		Foreground(glimmerOrange).
		Faint(true).
		Render(fmt.Sprintf("Selected: %d, Focused: %v", m.selected, m.focusedPane == PaneProfiles))

	var items []string
	for i, profile := range m.profiles {
		cursor := " "
		style := lipgloss.NewStyle().Foreground(glimmerFg)

		if i == m.selected {
			cursor = "▶"
			style = style.Foreground(glimmerYellow).Bold(true)
		}

		items = append(items, fmt.Sprintf("%s %s", cursor, style.Render(profile.Name)))
	}

	list := lipgloss.JoinVertical(lipgloss.Left, items...)

	return lipgloss.JoinVertical(lipgloss.Left, title, debugInfo, "", list)
}

// renderFilePane renders the middle pane with file list.
func (m Model) renderFilePane(height int) string {
	title := lipgloss.NewStyle().
		Foreground(glimmerBlue).
		Bold(true).
		Render("📄 FILES")

	if len(m.files) == 0 {
		placeholder := lipgloss.NewStyle().
			Foreground(glimmerFg).
			Faint(true).
			Render("Select a profile to view files...")
		return lipgloss.JoinVertical(lipgloss.Left, title, "", placeholder)
	}

	// Debug info
	debugInfo := lipgloss.NewStyle().
		Foreground(glimmerOrange).
		Faint(true).
		Render(fmt.Sprintf("Files: %d, Selected: %d", len(m.files), m.selectedFile))

	var items []string
	for i, file := range m.files {
		cursor := " "
		style := lipgloss.NewStyle().Foreground(glimmerFg)

		if i == m.selectedFile {
			cursor = "▶"
			style = style.Foreground(glimmerYellow).Bold(true)
		}

		// Indentation based on depth
		indent := ""
		for d := 0; d < file.Depth; d++ {
			indent += "  "
		}

		// Expand/collapse indicator for directories
		expandIndicator := ""
		if file.IsDir {
			if file.Expanded {
				expandIndicator = "▼ "
			} else {
				expandIndicator = "▶ "
			}
		} else {
			expandIndicator = "  "
		}

		// Format file/directory with icon
		icon := "📄"
		if file.IsDir {
			icon = "📁"
		}

		// Format size
		sizeStr := ""
		if !file.IsDir {
			sizeStr = style.Copy().Faint(true).Render(" " + formatSize(file.Size))
		}

		itemText := fmt.Sprintf("%s%s%s %s%s", indent, expandIndicator, icon, file.Name, sizeStr)
		items = append(items, fmt.Sprintf("%s %s", cursor, style.Render(itemText)))
	}

	list := lipgloss.JoinVertical(lipgloss.Left, items...)

	return lipgloss.JoinVertical(lipgloss.Left, title, debugInfo, "", list)
}

// formatSize formats a file size in human-readable format.
func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

// renderDetailPane renders the right pane with file details.
func (m Model) renderDetailPane(height int) string {
	title := lipgloss.NewStyle().
		Foreground(glimmerGreen).
		Bold(true).
		Render("ℹ️  DETAILS")

	if len(m.files) == 0 || m.selectedFile >= len(m.files) {
		placeholder := lipgloss.NewStyle().
			Foreground(glimmerFg).
			Faint(true).
			Render("Select a file to view details...")
		return lipgloss.JoinVertical(lipgloss.Left, title, "", placeholder)
	}

	file := m.files[m.selectedFile]

	labelStyle := lipgloss.NewStyle().
		Foreground(glimmerBlue).
		Bold(true)

	valueStyle := lipgloss.NewStyle().
		Foreground(glimmerFg)

	details := []string{
		fmt.Sprintf("%s %s", labelStyle.Render("Name:"), valueStyle.Render(file.Name)),
		"",
		fmt.Sprintf("%s %s", labelStyle.Render("Path:"), valueStyle.Render(file.Path)),
		"",
		fmt.Sprintf("%s %s", labelStyle.Render("Size:"), valueStyle.Render(formatSize(file.Size))),
		"",
		fmt.Sprintf("%s %s", labelStyle.Render("Type:"), valueStyle.Render(getFileType(file))),
		"",
		fmt.Sprintf("%s %s", labelStyle.Render("Modified:"), valueStyle.Render(file.ModificationDate.Format("2006-01-02 15:04:05"))),
	}

	detailsText := lipgloss.JoinVertical(lipgloss.Left, details...)

	return lipgloss.JoinVertical(lipgloss.Left, title, "", detailsText)
}

// getFileType returns a human-readable file type.
func getFileType(file models.FileInfo) string {
	if file.IsDir {
		return "Directory"
	}
	if file.Extension == "" {
		return "File"
	}
	return fmt.Sprintf("%s file", file.Extension)
}

func (m Model) renderFooter() string {
	var screenName string
	switch m.focusedPane {
	case PaneProfiles:
		screenName = "Profiles"
	case PaneFiles:
		screenName = "Files"
	case PaneDetails:
		screenName = "Details"
	}

	var keys []footer.LeftFooterDescription
	switch m.focusedPane {
	case PaneFiles:
		keys = []footer.LeftFooterDescription{
			{"TAB", "Switch Pane"},
			{"↑↓", "Navigate"},
			{"ENTER/SPACE", "Expand/Collapse"},
			{"ESC", "Quit"},
		}
	default:
		keys = []footer.LeftFooterDescription{
			{"TAB", "Switch Pane"},
			{"↑↓", "Navigate"},
			{"ENTER", "Select"},
			{"ESC", "Quit"},
		}
	}

	m.footer = footer.New(screenName, keys, m.width)

	return m.footer.Render()
}
