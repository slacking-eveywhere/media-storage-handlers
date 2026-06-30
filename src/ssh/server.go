// Package ssh exposes the TUI over SSH using charmbracelet/wish so the handler
// can be operated on a remote server, as required by SPECS.md.
package ssh

import (
	"context"
	"errors"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/activeterm"
	bm "github.com/charmbracelet/wish/bubbletea"
	wishlogging "github.com/charmbracelet/wish/logging"

	"github.com/slacking-eveywhere/media-storage-handler/internal/logging"
	"github.com/slacking-eveywhere/media-storage-handler/ui"
)

// Server holds the configuration of the SSH front-end.
type Server struct {
	Host        string
	Port        string
	HostKeyPath string
	Repo        ui.Repo
}

// teaHandler builds a fresh TUI model for each incoming session. Every session
// reads from the shared repository (the database).
func (s Server) teaHandler(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	logging.Info("ssh session from %s user=%s", sess.RemoteAddr(), sess.User())
	return ui.New(s.Repo), []tea.ProgramOption{tea.WithAltScreen()}
}

// ListenAndServe starts the SSH server and blocks until interrupted.
func (s Server) ListenAndServe() error {
	addr := net.JoinHostPort(s.Host, s.Port)
	srv, err := wish.NewServer(
		wish.WithAddress(addr),
		wish.WithHostKeyPath(s.HostKeyPath),
		wish.WithMiddleware(
			bm.Middleware(s.teaHandler),
			activeterm.Middleware(),
			wishlogging.Middleware(),
		),
	)
	if err != nil {
		logging.Error("create ssh server: %v", err)
		return err
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	logging.Info("starting SSH server on %s", addr)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			logging.Error("ssh server error: %v", err)
			done <- syscall.SIGTERM
		}
	}()

	<-done
	logging.Info("stopping SSH server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		logging.Error("ssh server shutdown: %v", err)
		return err
	}
	return nil
}
