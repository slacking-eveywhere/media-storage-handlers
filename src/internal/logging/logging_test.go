package logging

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

// capture redirects the package logger to an in-memory buffer at the given
// level and restores the previous state on cleanup.
func capture(t *testing.T, level Level) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	std.mu.Lock()
	prevOut, prevLevel := std.out, std.level
	std.out = buf
	std.level = level
	std.mu.Unlock()
	t.Cleanup(func() {
		std.mu.Lock()
		std.out = prevOut
		std.level = prevLevel
		std.mu.Unlock()
	})
	return buf
}

func TestEmitFormatIncludesLevelFunctionAndMessage(t *testing.T) {
	buf := capture(t, LevelDebug)

	Info("hello %s", "world")

	line := buf.String()
	if !strings.Contains(line, "INFO") {
		t.Errorf("missing level in %q", line)
	}
	if !strings.Contains(line, "logging.TestEmitFormatIncludesLevelFunctionAndMessage") {
		t.Errorf("missing function name in %q", line)
	}
	if !strings.Contains(line, "hello world") {
		t.Errorf("missing message in %q", line)
	}
	if !strings.HasSuffix(line, "\n") {
		t.Errorf("record not newline-terminated: %q", line)
	}
}

func TestLevelFilteringDropsLowerLevels(t *testing.T) {
	buf := capture(t, LevelWarn)

	Debug("debug line")
	Info("info line")
	Warn("warn line")
	Error("error line")

	out := buf.String()
	if strings.Contains(out, "debug line") || strings.Contains(out, "info line") {
		t.Errorf("records below threshold were emitted: %q", out)
	}
	if !strings.Contains(out, "warn line") || !strings.Contains(out, "error line") {
		t.Errorf("records at/above threshold were dropped: %q", out)
	}
}

func TestParseLevel(t *testing.T) {
	cases := map[string]Level{
		"debug":   LevelDebug,
		"INFO":    LevelInfo,
		"warning": LevelWarn,
		"err":     LevelError,
		"bogus":   LevelInfo,
	}
	for in, want := range cases {
		if got := ParseLevel(in); got != want {
			t.Errorf("ParseLevel(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestConcurrentEmitIsSafe(t *testing.T) {
	capture(t, LevelDebug)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			Info("concurrent")
		}()
	}
	wg.Wait()
}

func TestShortFunc(t *testing.T) {
	in := "github.com/x/y/internal/store.(*Store).Open"
	if got := shortFunc(in); got != "store.(*Store).Open" {
		t.Errorf("shortFunc = %q", got)
	}
}
