package ui

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"reflect"
	"syscall"
	"time"

	"golang.org/x/term"

	tea "github.com/charmbracelet/bubbletea"

	teaTable "github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/activeterm"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
	"github.com/muesli/termenv"
	"lambda.com/mediaStorageHandlers/internal/filesoperations"
	"lambda.com/mediaStorageHandlers/ui/table"
	"lambda.com/mediaStorageHandlers/ui/textInput"
)

var tab = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("#a65003")).
	BorderBackground(lipgloss.Color("#a65003"))

const (
	host = "localhost"
	port = "23235"
)

type sessionState int

const (
	inputText sessionState = iota
	tableView
)

type WindowSize struct {
	Width  int
	Height int
}

type UIModel struct {
	windowSize       WindowSize
	SshApp           *ssh.Server
	renderer         *lipgloss.Renderer
	term             string
	profile          string
	bg               string
	quitStyle        lipgloss.Style
	txtStyle         lipgloss.Style
	mainFolder       string
	inputFolderModel textInput.Model
	folderTableModel table.Model
	state            sessionState
}

func (m UIModel) Init() tea.Cmd { return nil }

func (m UIModel) View() string {
	var finalRender string

	input := m.inputFolderModel.Render()
	tbl := m.folderTableModel.Render()

	mainPanel := lipgloss.JoinVertical(lipgloss.Center, input, tbl)

	finalRender = lipgloss.Place(m.windowSize.Width, m.windowSize.Height, lipgloss.Center, lipgloss.Center, tab.Render(mainPanel))
	return finalRender
}

func (m UIModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.MouseMsg:
		msgStr := msg.String()
		slog.Debug("Mouse event of type that is not handled", "msg", msgStr)
	case tea.KeyMsg:
		cmd = tea.Batch(cmd, m.handleKeyInput(msg))
	default:
		slog.Info("Message of type that is not handled", "type", reflect.TypeOf(msg))
	}

	return m, tea.Batch(cmd)
}

func (m *UIModel) handleKeyInput(msg tea.KeyMsg) tea.Cmd {
	var textInputModel = m.inputFolderModel
	var folderTableModel = m.folderTableModel
	var inputCmd, tableCmd tea.Cmd
	var cmds []tea.Cmd

	switch msg.Type {
	case tea.KeyTab:
		if textInputModel.Input.Focused() {
			textInputModel.Input.Blur()
			folderTableModel.Table.Focus()
		} else if folderTableModel.Table.Focused() {
			folderTableModel.Table.Blur()
			textInputModel.Input.Focus()
		}
	case tea.KeyEnter:
		var targetPath string
		targetPath = ""
		if textInputModel.Input.Focused() {
			inputAbsPath, err := filepath.Abs(textInputModel.Input.Value())
			if err != nil {
				textInputModel.ErrorMsg = "Error getting absolute path: " + err.Error()
			}
			targetPath = inputAbsPath
		}

		if folderTableModel.Table.Focused() {
			slog.Info("Table focused, handling selection")

			selectedRow := folderTableModel.Table.SelectedRow()
			if selectedRow != nil {
				selectedAbsPath, err := filepath.Abs(filepath.Join(textInputModel.Input.Value(), selectedRow[0]))
				if err != nil {
					textInputModel.ErrorMsg = "Error getting absolute path: " + err.Error()
					return nil
				}

				item, err := os.Stat(selectedAbsPath)
				if err != nil {
					textInputModel.ErrorMsg = "Error accessing file: " + err.Error()
				} else {
					if item.IsDir() {
						targetPath = selectedAbsPath
					}
				}
			}
		}

		rows := [][]string{}
		rows = append(rows, []string{"..", "", "", ""})

		if targetPath != "" {
			textInputModel.Input.SetValue(targetPath)
			results, err := filesoperations.ListContentFolders(targetPath)
			if err != nil {
				textInputModel.ErrorMsg = "Error reading directory: " + err.Error()
			} else {
				for result := range results {
					if result.Error != nil {
						textInputModel.ErrorMsg = "Error loading info: " + result.Error.Error()
						return nil
					}

					file := result.FolderContentList

					fileType := "File"
					if file.IsDir {
						fileType = "Directory"
					}

					// Add the row with complete information
					rows = append(rows, teaTable.Row{
						file.Name(),           // Name
						fileType,              // Type (File/Directory)
						file.FormatSize(),     // Size
						file.ModificationDate, // Modified time
					})

				}
				folderTableModel.Table.GotoTop()
				update, tableCmd := folderTableModel.SetRows(rows)

				cmds = append(cmds, tableCmd)
				m.folderTableModel = update

			}
		}
	case tea.KeyCtrlC:
		return tea.Quit
	}
	m.inputFolderModel, inputCmd = textInputModel.HandleUpdate(msg)
	cmds = append(cmds, inputCmd)

	m.folderTableModel, tableCmd = folderTableModel.HandleUpdate(msg)
	cmds = append(cmds, tableCmd)

	return tea.Batch(cmds...)

}

// MakeUI creates the UI model for the SSH sessionsss
func MakeUI(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := s.Pty()
	physicalWidth := 80
	physicalHeight := 24

	if !term.IsTerminal(int(os.Stdout.Fd())) {
		physicalWidth, physicalHeight, _ = term.GetSize(int(os.Stdout.Fd()))
	} else {
		physicalWidth = int(pty.Window.Width)
		physicalHeight = int(pty.Window.Height)
	}

	renderer := bubbletea.MakeRenderer(s)
	txtStyle := renderer.NewStyle().Foreground(lipgloss.Color("10"))
	quitStyle := renderer.NewStyle().Foreground(lipgloss.Color("8"))
	bg := "light"

	if renderer.HasDarkBackground() {
		bg = "dark"
	}

	columns := []table.Column{
		{Title: "Name", Width: 25},
		{Title: "Type", Width: 10},
		{Title: "Size", Width: 10},
		{Title: "Modified", Width: 25},
	}

	folderTableModel := table.NewTableHandler(
		table.WithRenderer(renderer),
		table.WithHeight(5),
		table.WithWidth(80),
		table.WithColumns(columns),
	)
	inputFolderModel := textInput.InputHandler(renderer, "")

	windowsize := WindowSize{
		Width:  physicalWidth,
		Height: physicalHeight,
	}

	log.Info("height", physicalHeight, "width", physicalWidth)
	log.Info("ptyheight", pty.Window.Height, "ptywidth", pty.Window.Width)

	m := UIModel{
		windowSize:       windowsize,
		term:             pty.Term,
		renderer:         renderer,
		profile:          renderer.ColorProfile().Name(),
		bg:               bg,
		quitStyle:        quitStyle,
		txtStyle:         txtStyle,
		mainFolder:       "/media",
		inputFolderModel: inputFolderModel,
		folderTableModel: folderTableModel,
	}

	return m, []tea.ProgramOption{tea.WithAltScreen()}

}

// StartDirectTUI starts the TUI application directly in the current terminal (no SSH)
func StartDirectTUI() {
	// Detect terminal size
	width, height, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		width = 80
		height = 24
	}

	// Create renderer for the current terminal
	renderer := lipgloss.NewRenderer(os.Stdout)
	txtStyle := renderer.NewStyle().Foreground(lipgloss.Color("10"))
	quitStyle := renderer.NewStyle().Foreground(lipgloss.Color("8"))
	bg := "light"

	if renderer.HasDarkBackground() {
		bg = "dark"
	}

	// Define table columns
	columns := []table.Column{
		{Title: "Name", Width: 25},
		{Title: "Type", Width: 10},
		{Title: "Size", Width: 10},
		{Title: "Modified", Width: 25},
	}

	// Create table and input models
	folderTableModel := table.NewTableHandler(
		table.WithRenderer(renderer),
		table.WithHeight(10),
		table.WithWidth(80),
		table.WithColumns(columns),
	)
	inputFolderModel := textInput.InputHandler(renderer, "")

	windowsize := WindowSize{
		Width:  width,
		Height: height,
	}

	// Create the UI model
	m := UIModel{
		windowSize:       windowsize,
		term:             os.Getenv("TERM"),
		renderer:         renderer,
		profile:          renderer.ColorProfile().Name(),
		bg:               bg,
		quitStyle:        quitStyle,
		txtStyle:         txtStyle,
		mainFolder:       "/media",
		inputFolderModel: inputFolderModel,
		folderTableModel: folderTableModel,
	}

	// Start the Bubble Tea program
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		log.Fatal("Error running program:", err)
	}
}

func StartSshServer() {
	lipgloss.SetColorProfile(termenv.TrueColor) // for setting the color profile globally May be not suitable for all terminals

	s, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		wish.WithMiddleware(
			bubbletea.Middleware(MakeUI),
			activeterm.Middleware(),
			logging.Middleware(),
		),
	)

	if err != nil {
		log.Error("Could not start server", "error", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	log.Info("Starting SSH server", "host", host, "port", port)

	go func() {
		if err = s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Error("Could not start server", "error", err)
			done <- nil
		}
	}()

	<-done
	log.Info("Stopping SSH server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	defer func() { cancel() }()

	if err := s.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Error("Could not stop server", "error", err)
	}
}
