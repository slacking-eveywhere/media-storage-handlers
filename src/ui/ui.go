// Package ui implements the three-pane Bubble Tea interface described in
// SPECS.md: watched folders, the media items they contain, and the metadata of
// the selected item.
//
// The database is the single source of truth. The model never touches the
// filesystem itself; it reads folders and items through a Repo. The filesystem
// is only read behind Repo.AddFolder (path validation) and Repo.Scan
// (population), which persist their results before the model reloads from the
// database.
package ui

import (
	"context"
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/slacking-eveywhere/media-storage-handler/internal/logging"
	"github.com/slacking-eveywhere/media-storage-handler/internal/media"
	"github.com/slacking-eveywhere/media-storage-handler/internal/media/types"
	"github.com/slacking-eveywhere/media-storage-handler/ui/colors"
	"github.com/slacking-eveywhere/media-storage-handler/ui/footer"
	"github.com/slacking-eveywhere/media-storage-handler/ui/modal"
)

// Folder is a watched directory with an assigned media TYPE, as stored in the
// database.
type Folder struct {
	ID       int
	Name     string
	RootPath string
	Type     media.Type
}

// Repo is the data access boundary for the TUI. Every method is backed by the
// database; the two methods that read the filesystem (AddFolder, Scan) do so
// only to populate the database before returning.
type Repo interface {
	// Folders returns all watched folders.
	Folders(ctx context.Context) ([]Folder, error)
	// Items returns the stored items of a folder.
	Items(ctx context.Context, folderID int) ([]media.Item, error)
	// AddFolder validates that rootPath is a directory and registers it.
	AddFolder(ctx context.Context, name, rootPath string, t media.Type) (Folder, error)
	// SetFolderType changes a folder's TYPE.
	SetFolderType(ctx context.Context, folderID int, t media.Type) error
	// DeleteFolder removes a folder and its items.
	DeleteFolder(ctx context.Context, folderID int) error
	// Scan reads the folder from disk and replaces its stored items, returning
	// the number of items written.
	Scan(ctx context.Context, f Folder) (int, error)
	// SuggestPaths returns up to a handful of directory paths matching prefix,
	// used to assist path entry in the add-folder modal. Like AddFolder and
	// Scan it may read the filesystem; the model never reads it directly.
	SuggestPaths(ctx context.Context, prefix string) ([]string, error)
}

// Pane identifies the focused column.
type Pane int

const (
	PaneFolders Pane = iota
	PaneItems
	PaneDetails
)

// Model is the root Bubble Tea model.
type Model struct {
	repo Repo
	ctx  context.Context

	width       int
	height      int
	focusedPane Pane

	folders  []Folder
	selected int // 0 == "Add folder", i>=1 == folders[i-1]

	// items are the raw database rows for the selected folder; nodes is the
	// per-type projection of those rows for the directory addressed by nav.
	items        []media.Item
	nav          []string
	nodes        []types.Node
	selectedNode int

	status  string
	loadErr string

	ready         bool
	showModal     bool
	modal         modal.Model
	editingFolder int // index into folders being edited, -1 when adding
}

// New builds a model backed by repo and loads the watched folders from the
// database.
func New(repo Repo) Model {
	logging.Debug("building TUI model")
	m := Model{
		repo:          repo,
		ctx:           context.Background(),
		focusedPane:   PaneFolders,
		selected:      0,
		editingFolder: -1,
	}
	m.loadFolders()
	return m
}

// Init satisfies tea.Model.
func (m Model) Init() tea.Cmd { return nil }

// folderIndex maps the selection to a folders slice index, or -1 for the
// synthetic "Add folder" row.
func (m Model) folderIndex() int {
	if m.selected == 0 {
		return -1
	}
	return m.selected - 1
}

func (m Model) rowCount() int { return len(m.folders) + 1 }

// loadFolders reloads the watched folders from the database and refreshes the
// item list for the current selection.
func (m *Model) loadFolders() {
	folders, err := m.repo.Folders(m.ctx)
	if err != nil {
		logging.Error("load folders: %v", err)
		m.loadErr = "database unavailable: " + err.Error()
		m.folders = nil
		m.items = nil
		return
	}
	logging.Debug("loaded %d folders", len(folders))
	m.loadErr = ""
	m.folders = folders
	if m.selected >= m.rowCount() {
		m.selected = m.rowCount() - 1
	}
	if m.selected == 0 && len(folders) > 0 {
		m.selected = 1
	}
	m.loadItems()
}

// loadItems reloads the items of the selected folder from the database and
// rebuilds the projected nodes for the root navigation level.
func (m *Model) loadItems() {
	m.items = nil
	m.nav = nil
	m.nodes = nil
	m.selectedNode = 0

	idx := m.folderIndex()
	if idx < 0 || idx >= len(m.folders) {
		return
	}
	items, err := m.repo.Items(m.ctx, m.folders[idx].ID)
	if err != nil {
		logging.Error("load items of folder #%d: %v", m.folders[idx].ID, err)
		m.loadErr = err.Error()
		return
	}
	m.loadErr = ""
	m.items = items
	m.recomputeNodes()
}

// recomputeNodes rebuilds the items pane projection for the current folder and
// navigation breadcrumb, resetting the selection to the top.
func (m *Model) recomputeNodes() {
	m.nodes = nil
	m.selectedNode = 0
	idx := m.folderIndex()
	if idx < 0 || idx >= len(m.folders) {
		return
	}
	f := m.folders[idx]
	m.nodes = types.For(f.Type).Nodes(f.RootPath, m.items, m.nav)
}

// Update handles incoming messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		if m.showModal {
			return m.handleModalInput(msg)
		}
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc":
		return m, tea.Quit

	case "tab":
		m.focusedPane = Pane((int(m.focusedPane) + 1) % 3)
		return m, nil

	case "shift+tab":
		m.focusedPane = Pane((int(m.focusedPane) + 2) % 3)
		return m, nil

	case "up", "k":
		m.moveUp()
		return m, nil

	case "down", "j":
		m.moveDown()
		return m, nil

	case "r":
		// Manual refresh from the database.
		m.status = ""
		m.loadFolders()
		return m, nil

	case "s":
		// Scan the selected folder from disk into the database.
		if m.focusedPane == PaneFolders {
			m.scanSelected()
		}
		return m, nil

	case "t":
		// Cycle the TYPE of the selected folder and rescan it.
		if m.focusedPane == PaneFolders {
			m.cycleType()
		}
		return m, nil

	case "enter", " ":
		if m.focusedPane == PaneFolders {
			return m.openFolderModal()
		}
		if m.focusedPane == PaneItems {
			m.descend()
		}
		return m, nil

	case "right", "l":
		if m.focusedPane == PaneItems {
			m.descend()
		}
		return m, nil

	case "backspace", "left", "h":
		if m.focusedPane == PaneItems {
			m.ascend()
		}
		return m, nil
	}
	return m, nil
}

// descend opens the selected container node, pushing its segment onto the
// navigation breadcrumb and reprojecting the items pane.
func (m *Model) descend() {
	if m.selectedNode < 0 || m.selectedNode >= len(m.nodes) {
		return
	}
	n := m.nodes[m.selectedNode]
	if !n.Container {
		return
	}
	m.nav = append(m.nav, n.Segment)
	m.recomputeNodes()
}

// ascend leaves the current directory, popping the navigation breadcrumb.
func (m *Model) ascend() {
	if len(m.nav) == 0 {
		return
	}
	m.nav = m.nav[:len(m.nav)-1]
	m.recomputeNodes()
}

func (m *Model) moveUp() {
	switch m.focusedPane {
	case PaneFolders:
		if m.selected > 0 {
			m.selected--
			m.loadItems()
		}
	case PaneItems:
		if m.selectedNode > 0 {
			m.selectedNode--
		}
	}
}

func (m *Model) moveDown() {
	switch m.focusedPane {
	case PaneFolders:
		if m.selected < m.rowCount()-1 {
			m.selected++
			m.loadItems()
		}
	case PaneItems:
		if m.selectedNode < len(m.nodes)-1 {
			m.selectedNode++
		}
	}
}

func (m *Model) scanSelected() {
	idx := m.folderIndex()
	if idx < 0 || idx >= len(m.folders) {
		logging.Warn("scan requested with no folder selected")
		return
	}
	n, err := m.repo.Scan(m.ctx, m.folders[idx])
	if err != nil {
		logging.Error("scan folder %q: %v", m.folders[idx].Name, err)
		m.loadErr = err.Error()
		return
	}
	logging.Info("scanned %d items from %q", n, m.folders[idx].Name)
	m.status = fmt.Sprintf("scanned %d items from %s", n, m.folders[idx].Name)
	m.loadItems()
}

func (m *Model) cycleType() {
	idx := m.folderIndex()
	if idx < 0 || idx >= len(m.folders) {
		logging.Warn("type cycle requested with no folder selected")
		return
	}
	next := nextType(m.folders[idx].Type)
	if err := m.repo.SetFolderType(m.ctx, m.folders[idx].ID, next); err != nil {
		logging.Error("set folder %q type: %v", m.folders[idx].Name, err)
		m.loadErr = err.Error()
		return
	}
	logging.Info("folder %q type changed to %s", m.folders[idx].Name, next)
	m.folders[idx].Type = next
	m.status = "type changed; press 's' to rescan"
	m.loadItems()
}

func (m Model) openFolderModal() (tea.Model, tea.Cmd) {
	m.showModal = true
	opts := typeOptions()
	if idx := m.folderIndex(); idx >= 0 {
		m.modal = modal.New("Edit Folder", opts, m.folders[idx].Type)
		m.modal.NameInput = m.folders[idx].Name
		m.modal.PathInput = m.folders[idx].RootPath
		m.editingFolder = idx
	} else {
		m.modal = modal.New("Add Folder", opts, media.Document)
		m.editingFolder = -1
	}
	return m, nil
}

// typeOptions builds the modal's type selector from the registered handlers, so
// the available types and their labels stay defined in the types package.
func typeOptions() []modal.TypeOption {
	handlers := types.All()
	opts := make([]modal.TypeOption, 0, len(handlers))
	for _, h := range handlers {
		opts = append(opts, modal.TypeOption{Type: h.Type(), Label: h.Label()})
	}
	return opts
}

func (m Model) handleModalInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.showModal = false
		return m, nil

	case "tab":
		m.modal.FocusedInput = (m.modal.FocusedInput + 1) % 4
		m.afterFocusChange()
		return m, nil

	case "shift+tab":
		m.modal.FocusedInput = (m.modal.FocusedInput + 3) % 4
		m.afterFocusChange()
		return m, nil

	case "left":
		if m.modal.FocusedInput == modal.FocusButtons {
			m.modal.FocusedButton = modal.ButtonType((int(m.modal.FocusedButton) + 2) % 3)
		}
		return m, nil

	case "right":
		if m.modal.FocusedInput == modal.FocusButtons {
			m.modal.FocusedButton = modal.ButtonType((int(m.modal.FocusedButton) + 1) % 3)
		}
		return m, nil

	case "up":
		if m.modal.FocusedInput == modal.FocusPath && len(m.modal.Suggestions) > 0 {
			if m.modal.SelectedSuggestion > 0 {
				m.modal.SelectedSuggestion--
			} else {
				m.modal.SelectedSuggestion = -1
			}
		}
		if m.modal.FocusedInput == modal.FocusType && m.modal.TypeIndex > 0 {
			m.modal.TypeIndex--
		}
		return m, nil

	case "down":
		if m.modal.FocusedInput == modal.FocusPath && len(m.modal.Suggestions) > 0 {
			if m.modal.SelectedSuggestion < len(m.modal.Suggestions)-1 {
				m.modal.SelectedSuggestion++
			}
		}
		if m.modal.FocusedInput == modal.FocusType && m.modal.TypeIndex < len(m.modal.Types)-1 {
			m.modal.TypeIndex++
		}
		return m, nil

	case "enter":
		// On the path field, enter accepts the highlighted suggestion (and lets
		// the user drill deeper) rather than submitting the form.
		if m.modal.FocusedInput == modal.FocusPath && m.modal.SelectedSuggestion >= 0 &&
			m.modal.SelectedSuggestion < len(m.modal.Suggestions) {
			m.modal.PathInput = m.modal.Suggestions[m.modal.SelectedSuggestion]
			m.refreshSuggestions()
			return m, nil
		}
		if m.modal.FocusedInput == modal.FocusButtons {
			return m.applyModal()
		}
		return m, nil

	case "backspace":
		if m.modal.FocusedInput == modal.FocusName && len(m.modal.NameInput) > 0 {
			m.modal.NameInput = m.modal.NameInput[:len(m.modal.NameInput)-1]
		} else if m.modal.FocusedInput == modal.FocusPath && len(m.modal.PathInput) > 0 {
			m.modal.PathInput = m.modal.PathInput[:len(m.modal.PathInput)-1]
			m.refreshSuggestions()
		}
		return m, nil

	default:
		if len(msg.String()) == 1 {
			switch m.modal.FocusedInput {
			case modal.FocusName:
				m.modal.NameInput += msg.String()
			case modal.FocusPath:
				m.modal.PathInput += msg.String()
				m.refreshSuggestions()
			}
		}
	}
	return m, nil
}

// afterFocusChange recomputes path suggestions when the path field gains focus
// and clears them otherwise.
func (m *Model) afterFocusChange() {
	if m.modal.FocusedInput == modal.FocusPath {
		m.refreshSuggestions()
		return
	}
	m.modal.Suggestions = nil
	m.modal.SelectedSuggestion = -1
}

// refreshSuggestions queries the repository for directory suggestions matching
// the current path input, capped at modal.MaxSuggestions.
func (m *Model) refreshSuggestions() {
	sugg, err := m.repo.SuggestPaths(m.ctx, m.modal.PathInput)
	if err != nil {
		logging.Warn("path suggestions for %q: %v", m.modal.PathInput, err)
		sugg = nil
	}
	if len(sugg) > modal.MaxSuggestions {
		sugg = sugg[:modal.MaxSuggestions]
	}
	m.modal.Suggestions = sugg
	m.modal.SelectedSuggestion = -1
}

func (m Model) applyModal() (tea.Model, tea.Cmd) {
	switch m.modal.FocusedButton {
	case modal.ButtonCancel:
		m.showModal = false

	case modal.ButtonDelete:
		if idx := m.editingFolder; idx >= 0 && idx < len(m.folders) {
			if err := m.repo.DeleteFolder(m.ctx, m.folders[idx].ID); err != nil {
				logging.Error("delete folder %q: %v", m.folders[idx].Name, err)
				m.loadErr = err.Error()
			} else {
				logging.Info("folder %q removed", m.folders[idx].Name)
				m.status = "folder removed"
			}
		}
		m.showModal = false
		m.loadFolders()

	case modal.ButtonCreate:
		if m.modal.NameInput != "" && m.modal.PathInput != "" {
			t := m.modal.SelectedType()
			if _, err := m.repo.AddFolder(m.ctx, m.modal.NameInput, m.modal.PathInput, t); err != nil {
				logging.Error("add folder %q: %v", m.modal.PathInput, err)
				m.loadErr = err.Error()
				m.showModal = false
				return m, nil
			}
			logging.Info("folder %q added at %q (type %s)", m.modal.NameInput, m.modal.PathInput, t)
			m.status = "folder saved; press 's' to scan it"
		}
		m.showModal = false
		m.loadFolders()
	}
	return m, nil
}

func nextType(t media.Type) media.Type {
	all := media.Types()
	for i, v := range all {
		if v == t {
			return all[(i+1)%len(all)]
		}
	}
	return media.Document
}

// View renders the whole interface.
func (m Model) View() string {
	if !m.ready {
		// Render with a sane default size so the model is testable headless.
		m.width, m.height = 120, 40
	}

	footerHeight := 2
	contentHeight := m.height - footerHeight - 1

	// Panel 1 takes a quarter of the width; panels 2 and 3 share the remaining
	// three quarters equally. paneChrome accounts for each pane's left+right
	// border, which lipgloss draws outside the configured content width.
	const paneChrome = 2
	budget := m.width - 3*paneChrome
	if budget < 3 {
		budget = 3
	}
	pane1Width := budget / 4
	rest := budget - pane1Width
	pane2Width := rest / 2
	pane3Width := rest - pane2Width

	folderPane := m.paneStyle(pane1Width, contentHeight, m.focusedPane == PaneFolders).Render(m.renderFolderPane())
	itemPane := m.paneStyle(pane2Width, contentHeight, m.focusedPane == PaneItems).Render(m.renderItemPane())
	detailPane := m.paneStyle(pane3Width, contentHeight, m.focusedPane == PaneDetails).Render(m.renderDetailPane())

	content := lipgloss.JoinHorizontal(lipgloss.Top, folderPane, itemPane, detailPane)
	mainView := lipgloss.JoinVertical(lipgloss.Left, content, m.renderFooter())

	if m.showModal {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, m.modal.Render())
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Left, lipgloss.Top, mainView)
}

func (m Model) paneStyle(width, height int, focused bool) lipgloss.Style {
	borderColor := colors.Border
	if focused {
		borderColor = colors.BorderFocus
	}
	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		BorderStyle(lipgloss.ThickBorder()).
		BorderForeground(borderColor).
		Padding(1, 2)
}

func (m Model) renderFolderPane() string {
	title := lipgloss.NewStyle().Foreground(colors.Purple).Bold(true).Render("FOLDERS")

	var rows []string
	rows = append(rows, m.folderRow("➕ Add folder…", m.selected == 0))
	for i, f := range m.folders {
		label := fmt.Sprintf("%s  [%s]", f.Name, f.Type)
		rows = append(rows, m.folderRow(label, m.selected == i+1))
	}

	hint := lipgloss.NewStyle().Foreground(colors.Subtext).Render("t: type  s: scan  enter: edit  r: refresh")
	list := lipgloss.JoinVertical(lipgloss.Left, rows...)
	return lipgloss.JoinVertical(lipgloss.Left, title, "", list, "", hint)
}

func (m Model) folderRow(label string, selected bool) string {
	cursor := " "
	style := lipgloss.NewStyle().Foreground(colors.Foreground)
	if selected {
		cursor = "▶"
		style = style.Foreground(colors.Yellow).Bold(true)
	}
	return fmt.Sprintf("%s %s", cursor, style.Render(label))
}

func (m Model) renderItemPane() string {
	title := lipgloss.NewStyle().Foreground(colors.Blue).Bold(true).Render("ITEMS")

	if m.loadErr != "" {
		errLine := lipgloss.NewStyle().Foreground(colors.Red).Render("error: " + m.loadErr)
		return lipgloss.JoinVertical(lipgloss.Left, title, "", errLine)
	}

	crumb := "/"
	if len(m.nav) > 0 {
		crumb = "/ " + strings.Join(m.nav, " / ")
	}
	crumbLine := lipgloss.NewStyle().Foreground(colors.Subtext).Render(crumb)

	if len(m.nodes) == 0 {
		msg := "No items. Press 's' to scan."
		if len(m.nav) > 0 {
			msg = "Empty. Press backspace to go up."
		}
		placeholder := lipgloss.NewStyle().Foreground(colors.Subtext).Render(msg)
		return lipgloss.JoinVertical(lipgloss.Left, title, crumbLine, "", placeholder)
	}

	count := lipgloss.NewStyle().Foreground(colors.Subtext).
		Render(fmt.Sprintf("%d items", len(m.nodes)))

	var rows []string
	for i, n := range m.nodes {
		cursor := " "
		style := lipgloss.NewStyle().Foreground(colors.Foreground)
		if i == m.selectedNode {
			cursor = "▶"
			style = style.Foreground(colors.Yellow).Bold(true)
		}
		rows = append(rows, fmt.Sprintf("%s %s %s", cursor, nodeIcon(n), style.Render(truncate(n.Label, 40))))
	}
	list := lipgloss.JoinVertical(lipgloss.Left, rows...)
	return lipgloss.JoinVertical(lipgloss.Left, title, crumbLine, count, "", list)
}

func (m Model) renderDetailPane() string {
	title := lipgloss.NewStyle().Foreground(colors.Green).Bold(true).Render("DETAILS")

	if m.selectedNode < 0 || m.selectedNode >= len(m.nodes) {
		placeholder := lipgloss.NewStyle().Foreground(colors.Subtext).Render("Select an item to view its metadata.")
		return lipgloss.JoinVertical(lipgloss.Left, title, "", placeholder)
	}

	node := m.nodes[m.selectedNode]
	if node.Item == nil {
		hint := lipgloss.NewStyle().Foreground(colors.Subtext).Render("Folder — press enter to open.")
		return lipgloss.JoinVertical(lipgloss.Left, title, "", hint)
	}

	it := *node.Item
	label := lipgloss.NewStyle().Foreground(colors.Blue).Bold(true)
	value := lipgloss.NewStyle().Foreground(colors.Foreground)

	lines := []string{
		fmt.Sprintf("%s %s", label.Render("Title:"), value.Render(it.Title)),
		fmt.Sprintf("%s %s", label.Render("Type:"), value.Render(string(it.Type))),
		fmt.Sprintf("%s %s", label.Render("Path:"), value.Render(it.Path)),
	}
	if it.Size > 0 {
		lines = append(lines, fmt.Sprintf("%s %s", label.Render("Size:"), value.Render(formatSize(it.Size))))
	}
	if !it.ModTime.IsZero() {
		lines = append(lines, fmt.Sprintf("%s %s", label.Render("Modified:"), value.Render(it.ModTime.Format("2006-01-02 15:04:05"))))
	}

	for _, k := range sortedKeys(it.Meta) {
		lines = append(lines, fmt.Sprintf("%s %s", label.Render(capitalize(k)+":"), value.Render(it.Meta[k])))
	}

	if len(it.Children) > 0 {
		lines = append(lines, "", label.Render("Episodes:"))
		for _, ep := range it.Children {
			lines = append(lines, value.Render("  "+ep.Title))
		}
	}

	body := lipgloss.JoinVertical(lipgloss.Left, lines...)
	return lipgloss.JoinVertical(lipgloss.Left, title, "", body)
}

func (m Model) renderFooter() string {
	var screen string
	switch m.focusedPane {
	case PaneFolders:
		screen = "Folders"
	case PaneItems:
		screen = "Items"
	case PaneDetails:
		screen = "Details"
	}
	if m.status != "" {
		screen = m.status
	}

	keys := []footer.LeftFooterDescription{
		{Key: "TAB", Description: "Switch Pane"},
		{Key: "↑↓", Description: "Navigate"},
	}
	if m.focusedPane == PaneFolders {
		keys = append(keys,
			footer.LeftFooterDescription{Key: "s", Description: "Scan"},
			footer.LeftFooterDescription{Key: "t", Description: "Type"},
			footer.LeftFooterDescription{Key: "ENTER", Description: "Edit"})
	}
	if m.focusedPane == PaneItems {
		keys = append(keys,
			footer.LeftFooterDescription{Key: "→/ENTER", Description: "Open"},
			footer.LeftFooterDescription{Key: "←/BKSP", Description: "Up"})
	}
	keys = append(keys, footer.LeftFooterDescription{Key: "ESC", Description: "Quit"})

	return footer.New(screen, keys, m.width).Render()
}

func nodeIcon(n types.Node) string {
	if n.Container {
		return "📁"
	}
	if n.Item != nil {
		return typeIcon(n.Item.Type)
	}
	return "📄"
}

// truncate shortens s to at most max runes, appending an ellipsis, so a long
// label cannot wrap and disturb the pane layout.
func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max < 1 {
		return ""
	}
	return string(r[:max-1]) + "…"
}

func typeIcon(t media.Type) string {
	switch t {
	case media.Movie:
		return "🎬"
	case media.Serie:
		return "📺"
	case media.Music:
		return "🎵"
	case media.Ebook:
		return "📚"
	default:
		return "📄"
	}
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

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
