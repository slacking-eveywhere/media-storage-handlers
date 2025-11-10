package table

import (
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	purple      = lipgloss.Color("#770373")
	purpleFaded = lipgloss.Color("#ea79e7")
	orange      = lipgloss.Color("#d26505")
	orangeFaded = lipgloss.Color("#f5b781")
	lightGray   = lipgloss.Color("#d8d4d8")
	// black       = lipgloss.Color("#000000")

	baseStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.ThickBorder()).
			BorderForeground(lightGray)

	headerStyle   = lipgloss.NewStyle().Foreground(purple).Bold(true).Align(lipgloss.Center)
	selectedStyle = lipgloss.NewStyle().Foreground(orange).Background(purple).Bold(true)

	headerStyleUnfocus   = lipgloss.NewStyle().Foreground(purpleFaded).Bold(true).Align(lipgloss.Center)
	selectedStyleUnfocus = lipgloss.NewStyle().Foreground(orangeFaded).Background(purpleFaded).Bold(true)
	// cellStyle     = lipgloss.NewStyle().Padding(0, 1).Width(14)
	// oddRowStyle   = cellStyle.Foreground(gray)
	// evenRowStyle  = cellStyle.Foreground(lightGray)
)

type Column struct {
	Title string
	Width int
}

type TableOptions struct {
	renderer *lipgloss.Renderer
	width    int
	height   int
	Focused  bool
	columns  []table.Column
	rows     []table.Row
}

type TableOption func(*TableOptions)

func WithRenderer(renderer *lipgloss.Renderer) TableOption {
	return func(opts *TableOptions) {
		opts.renderer = renderer
	}
}
func WithWidth(width int) TableOption {
	return func(opts *TableOptions) {
		opts.width = width
	}
}
func WithHeight(height int) TableOption {
	return func(opts *TableOptions) {
		opts.height = height
	}
}
func WithFocused(focused bool) TableOption {
	return func(opts *TableOptions) {
		opts.Focused = focused
	}
}
func WithColumns(columns []Column) TableOption {
	return func(opts *TableOptions) {
		for _, col := range columns {
			opts.columns = append(opts.columns, table.Column{
				Title: col.Title,
				Width: col.Width,
			})
		}
	}
}
func WithRows(rows []string) TableOption {
	return func(opts *TableOptions) {
		for _, row := range rows {
			opts.rows = append(opts.rows, table.Row{
				row,
			})
		}
	}
}

type TableSize struct {
	Width  int
	Height int
}

type Model struct {
	Renderer *lipgloss.Renderer
	Size     TableSize
	Table    table.Model
	TxtStyle lipgloss.Style
	Selected string
	rows     []table.Row
	columns  []table.Column
}

func (m Model) Init() tea.Cmd { return nil }

// func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
// 	var cmd tea.Cmd
// 	// switch msg := msg.(type) {
// 	// case tea.KeyMsg:
// 	// 	switch msg.String() {
// 	// 	case "esc":
// 	// 		if m.table.Focused() {
// 	// 			m.table.Blur()
// 	// 		} else {
// 	// 			m.table.Focus()
// 	// 		}
// 	// 	case "q", "ctrl+c":
// 	// 		return m, tea.Quit
// 	// 	// case "enter":

// 	// 	default:
// 	// 		// Update the input field
// 	// 		if !m.table.Focused() {
// 	// 			m.selected += msg.String()
// 	// 		}
// 	// 	}
// 	// }

// 	s := table.DefaultStyles()
// 	if m.Table.Focused() {
// 		s.Header = headerStyle
// 		s.Selected = selectedStyle
// 	} else {
// 		s.Header = headerStyleUnfocus
// 		s.Selected = selectedStyleUnfocus
// 	}
// 	m.Table.SetStyles(s)
// 	m.Table.SetRows(m.rows)

// 	m.Table, cmd = m.Table.Update(msg)
// 	return m, cmd
// }

func (m *Model) Render() string {
	var builder strings.Builder

	s := table.DefaultStyles()
	if m.Table.Focused() {
		s.Header = headerStyle
		s.Selected = selectedStyle
	} else {
		s.Header = headerStyleUnfocus
		s.Selected = selectedStyleUnfocus
	}

	m.Table.SetStyles(s)
	builder.WriteString(baseStyle.Render(m.Table.View()))
	return builder.String()
}

func (m *Model) SetRows(rows [][]string) (Model, tea.Cmd) {
	var cmd tea.Cmd

	m.rows = make([]table.Row, 0, len(rows))
	for _, row := range rows {
		m.rows = append(m.rows, table.Row(row))
	}

	m.Table.SetRows(m.rows)
	m.Table, cmd = m.Table.Update(tea.KeyMsg{})

	return *m, cmd
}

func (m *Model) HandleUpdate(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd

	m.Table, cmd = m.Table.Update(msg)
	return *m, cmd
}

func NewTableHandler(options ...TableOption) Model {
	opts := TableOptions{
		width:   80,
		height:  20,
		Focused: false,
		columns: []table.Column{},
		rows:    []table.Row{},
	}

	for _, o := range options {
		o(&opts)
	}

	return TableHandler(opts)
}

func TableHandler(options TableOptions) Model {

	// columns := []table.Column{
	// 	{Title: "Name", Width: 30},
	// 	{Title: "Type", Width: 15},
	// 	{Title: "Size", Width: 15},
	// 	{Title: "Modified", Width: 25},
	// }
	// rows := []table.Row{}

	tableSize := TableSize{
		Width:  options.width,
		Height: options.height,
	}

	t := table.New(
		table.WithColumns(options.columns),
		table.WithRows(options.rows),
		table.WithHeight(tableSize.Height),
		table.WithWidth(tableSize.Width),
		table.WithFocused(options.Focused),
	)

	s := table.DefaultStyles()
	s.Header = headerStyle
	s.Selected = selectedStyle
	t.SetStyles(s)

	m := Model{
		Renderer: options.renderer,
		Table:    t,
		Size:     tableSize,
		TxtStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("10")),
		Selected: "",
		rows:     options.rows,
		columns:  options.columns,
	}

	return m
}
