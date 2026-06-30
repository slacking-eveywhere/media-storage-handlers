// Package logging provides a small leveled logger shared by every package of
// the application.
//
// A single configured logger fans each record out to up to three destinations:
//
//   - a log file inside the project (default .logs/msh.log, git-ignored), which
//     is the destination that can be tailed in real time while the TUI owns the
//     terminal;
//   - the console (stderr), useful for the CLI and the SSH server but garbling a
//     local TUI, hence disabled by default for the `tui` command;
//   - an external syslog daemon, local or over the network.
//
// Records are formatted as "date LEVEL function message" so the originating
// function is always visible. Configuration is read from the environment and may
// be overridden per command by flags (see RegisterFlags).
package logging

import (
	"flag"
	"fmt"
	"io"
	"log/syslog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Level is the severity of a log record.
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "?"
	}
}

// ParseLevel maps a textual level to a Level, defaulting to LevelInfo.
func ParseLevel(s string) Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug
	case "warn", "warning":
		return LevelWarn
	case "error", "err":
		return LevelError
	default:
		return LevelInfo
	}
}

// Config describes the desired logging destinations and verbosity.
type Config struct {
	File     string // path to the log file; empty disables file logging
	LevelStr string // textual level: debug|info|warn|error
	Console  bool   // also write records to stderr
	Syslog   string // syslog address, e.g. "udp://host:514" or "local"; empty disables it
	Tag      string // syslog tag
}

const (
	defaultFile = ".logs/msh.log"
	defaultTag  = "msh"
	timeLayout  = "2006-01-02T15:04:05"
)

// FromEnv builds a Config from the MSH_LOG_* / MSH_SYSLOG environment variables.
func FromEnv() *Config {
	return &Config{
		File:     getenv("MSH_LOG_FILE", defaultFile),
		LevelStr: getenv("MSH_LOG_LEVEL", "info"),
		Console:  parseBool(os.Getenv("MSH_LOG_CONSOLE"), true),
		Syslog:   os.Getenv("MSH_SYSLOG"),
		Tag:      getenv("MSH_SYSLOG_TAG", defaultTag),
	}
}

// RegisterFlags seeds a Config from the environment, binds it to standard flags
// on fs and returns it. consoleDefault sets the console destination unless the
// MSH_LOG_CONSOLE environment variable is explicitly set. Call Setup after fs is
// parsed.
func RegisterFlags(fs *flag.FlagSet, consoleDefault bool) *Config {
	c := FromEnv()
	if _, ok := os.LookupEnv("MSH_LOG_CONSOLE"); !ok {
		c.Console = consoleDefault
	}
	fs.StringVar(&c.File, "log-file", c.File, "log file path (also MSH_LOG_FILE)")
	fs.StringVar(&c.LevelStr, "log-level", c.LevelStr, "log level: debug|info|warn|error (also MSH_LOG_LEVEL)")
	fs.BoolVar(&c.Console, "log-console", c.Console, "also write logs to stderr (also MSH_LOG_CONSOLE)")
	fs.StringVar(&c.Syslog, "syslog", c.Syslog, "syslog address, e.g. udp://host:514 or 'local' (also MSH_SYSLOG)")
	return c
}

// Logger fans records out to a writer (file and/or console) and optionally to
// syslog. The zero value is unusable; obtain the package logger through Setup.
type Logger struct {
	mu      sync.Mutex
	out     io.Writer
	level   Level
	syslog  *syslog.Writer
	closers []io.Closer
}

var std = &Logger{out: os.Stderr, level: LevelInfo}

// Setup configures the package logger from c and returns a function that
// releases the file and syslog handles. When the file cannot be opened or
// syslog cannot be reached it falls back to whatever destinations remain and
// returns a non-nil error describing the problem; logging stays usable.
func Setup(c *Config) (func() error, error) {
	level := ParseLevel(c.LevelStr)

	var (
		writers  []io.Writer
		closers  []io.Closer
		setupErr error
	)

	if c.File != "" {
		if dir := filepath.Dir(c.File); dir != "" && dir != "." {
			_ = os.MkdirAll(dir, 0o755)
		}
		f, err := os.OpenFile(c.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			setupErr = fmt.Errorf("open log file %s: %w", c.File, err)
		} else {
			writers = append(writers, f)
			closers = append(closers, f)
		}
	}
	if c.Console {
		writers = append(writers, os.Stderr)
	}

	var out io.Writer
	switch len(writers) {
	case 0:
		out = io.Discard
	case 1:
		out = writers[0]
	default:
		out = io.MultiWriter(writers...)
	}

	var sw *syslog.Writer
	if c.Syslog != "" {
		w, err := dialSyslog(c.Syslog, c.Tag)
		if err != nil {
			if setupErr == nil {
				setupErr = fmt.Errorf("connect syslog %s: %w", c.Syslog, err)
			}
		} else {
			sw = w
			closers = append(closers, w)
		}
	}

	std.mu.Lock()
	std.out = out
	std.level = level
	std.syslog = sw
	std.closers = closers
	std.mu.Unlock()

	closeFn := func() error {
		std.mu.Lock()
		defer std.mu.Unlock()
		var err error
		for _, cl := range std.closers {
			if e := cl.Close(); e != nil {
				err = e
			}
		}
		std.closers = nil
		std.out = os.Stderr
		std.syslog = nil
		return err
	}
	return closeFn, setupErr
}

// Debug, Info, Warn and Error emit a record at the matching level. The first
// argument is a format string interpreted like fmt.Sprintf when extra arguments
// are supplied.
func Debug(format string, args ...any) { std.emit(LevelDebug, format, args...) }
func Info(format string, args ...any)  { std.emit(LevelInfo, format, args...) }
func Warn(format string, args ...any)  { std.emit(LevelWarn, format, args...) }
func Error(format string, args ...any) { std.emit(LevelError, format, args...) }

func (l *Logger) emit(level Level, format string, args ...any) {
	l.mu.Lock()
	enabled := level >= l.level
	out := l.out
	sw := l.syslog
	l.mu.Unlock()
	if !enabled {
		return
	}

	fn := "?"
	if pc, _, _, ok := runtime.Caller(2); ok {
		if f := runtime.FuncForPC(pc); f != nil {
			fn = shortFunc(f.Name())
		}
	}

	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	}
	line := fmt.Sprintf("%s %-5s %s %s\n", time.Now().Format(timeLayout), level, fn, msg)

	l.mu.Lock()
	_, _ = io.WriteString(out, line)
	l.mu.Unlock()

	if sw != nil {
		record := fn + " " + msg
		switch level {
		case LevelDebug:
			_ = sw.Debug(record)
		case LevelInfo:
			_ = sw.Info(record)
		case LevelWarn:
			_ = sw.Warning(record)
		case LevelError:
			_ = sw.Err(record)
		}
	}
}

// dialSyslog connects to a syslog daemon. addr is one of:
//
//	"local"            the local daemon
//	"udp://host:514"   a remote daemon over UDP
//	"tcp://host:514"   a remote daemon over TCP
//	"host:514"         defaults to UDP
func dialSyslog(addr, tag string) (*syslog.Writer, error) {
	if tag == "" {
		tag = defaultTag
	}
	const priority = syslog.LOG_INFO | syslog.LOG_USER
	if addr == "local" {
		return syslog.New(priority, tag)
	}
	network, raddr := "udp", addr
	if i := strings.Index(addr, "://"); i >= 0 {
		network, raddr = addr[:i], addr[i+3:]
	}
	return syslog.Dial(network, raddr, priority, tag)
}

// shortFunc trims the package path from a fully-qualified function name,
// keeping e.g. "store.(*Store).Open".
func shortFunc(name string) string {
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	return name
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseBool(s string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
