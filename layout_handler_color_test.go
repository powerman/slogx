package slogx_test

import (
	"bytes"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/powerman/slogx"
)

type terminalWriter struct{ io.Writer }

type terminalInfo struct{ os.FileInfo }

func (terminalWriter) Stat() (os.FileInfo, error) { return terminalInfo{}, nil }
func (terminalInfo) Mode() os.FileMode            { return os.ModeCharDevice }

func TestLayoutHandler_ColorAuto(t *testing.T) {
	for _, name := range []string{"NO_COLOR", "CLICOLOR_FORCE", "FORCE_COLOR", "GO_TEST_COLOR"} {
		t.Setenv(name, "")
	}
	t.Setenv("TERM", "xterm")
	const format = " [\x1b[1;32m%s\x1b[0m]"
	opts := slogx.LayoutHandlerOptions{Format: map[string]string{slog.MessageKey: format}}
	var buf bytes.Buffer
	check := func(w io.Writer, want string) {
		t.Helper()
		buf.Reset()
		h := slogx.NewLayoutHandler(w, &opts)
		err := h.Handle(t.Context(), slog.NewRecord(time.Time{}, slog.LevelInfo, "test", 0))
		if err != nil {
			t.Fatal(err)
		}
		if got := buf.String(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	const plain = "level=INFO [test]\n"
	const colored = "level=INFO [\x1b[1;32mtest\x1b[0m]\n"
	check(&buf, plain) // A buffer is not a terminal.
	term := terminalWriter{&buf}
	check(term, colored)
	t.Setenv("TERM", "dumb")
	check(term, plain)
	t.Setenv("TERM", "")
	check(term, plain)
	t.Setenv("CLICOLOR_FORCE", "0")
	t.Setenv("FORCE_COLOR", "0")
	check(&buf, plain)
	t.Setenv("GO_TEST_COLOR", "1")
	check(&buf, colored)
	t.Setenv("GO_TEST_COLOR", "")
	t.Setenv("FORCE_COLOR", "1")
	check(&buf, colored)
	t.Setenv("FORCE_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "1")
	check(&buf, colored)
	opts.Color = new(false)
	check(&buf, plain)
	opts.Color = nil
	t.Setenv("NO_COLOR", "1")
	check(&buf, plain)
	opts.Color = new(true)
	check(&buf, colored)
}

func TestLayoutHandler_ColorDefaults(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	opts := slogx.LayoutHandlerOptions{
		Color:         new(true),
		KeyColor:      "\x1b[34m",
		ValueColor:    "\x1b[32m",
		LevelColors:   map[slog.Level]string{slog.LevelError: "\x1b[31m", slog.LevelInfo: ""},
		MessageColors: map[slog.Level]string{slog.LevelError: "\x1b[33m", slog.LevelInfo: ""},
		PrefixKeys:    []string{"g.a b"},
		Format:        map[string]string{slog.TimeKey: "", "g.id": " (#%v)"},
	}
	logger := slog.New(slogx.NewLayoutHandler(&buf, &opts)).WithGroup("g").With("a b", "a b")
	logger.Error("bad input", "id", 3)
	logger.Info("ok")
	const group = " \x1b[34m\"g.a b\"=\x1b[0m\x1b[32m\"a b\"\x1b[0m"
	const want = "\x1b[34mlevel=\x1b[0m\x1b[31mERROR\x1b[0m" + group +
		" \x1b[34mmsg=\x1b[0m\x1b[33m\"bad input\"\x1b[0m (#3)\n" +
		"\x1b[34mlevel=\x1b[0mINFO" + group +
		" \x1b[34mmsg=\x1b[0mok\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLayoutHandler_ColorFormat(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	opts := slogx.LayoutHandlerOptions{
		Color:         new(true),
		LevelColors:   map[slog.Level]string{slog.LevelWarn: "\x1b[31m"},
		MessageColors: map[slog.Level]string{slog.LevelWarn: "\x1b[33m"},
		Format: map[string]string{
			slog.TimeKey:    "",
			slog.LevelKey:   "[%3.3s]",
			slog.MessageKey: " <%5.3s>",
		},
	}
	slog.New(slogx.NewLayoutHandler(&buf, &opts)).Warn("abcd")
	const want = "[\x1b[31mWRN\x1b[0m] <\x1b[33m  ab…\x1b[0m>\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	buf.Reset()
	opts.Format[slog.LevelKey] = ""
	opts.Format[slog.MessageKey] = "REDACTED"
	slog.New(slogx.NewLayoutHandler(&buf, &opts)).Warn("secret")
	if got := buf.String(); got != "REDACTED\n" {
		t.Errorf("got %q, want redaction without color codes", got)
	}
}

func TestLayoutHandler_ColorDisabled(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	opts := slogx.LayoutHandlerOptions{
		Color:         new(false),
		KeyColor:      "\x1b[34m",
		ValueColor:    "\x1b[32m",
		LevelColors:   map[slog.Level]string{slog.LevelInfo: "\x1b[31m"},
		MessageColors: map[slog.Level]string{slog.LevelInfo: "\x1b[33m"},
		Format: map[string]string{
			slog.TimeKey:    "",
			slog.MessageKey: " \x1b]8;;url\x1b\\\x1b[38;5;42m%s\x1b(B\x1b[m\x1b]8;;\x07",
		},
	}
	// Only Format is stripped, not the raw message supplied for %s.
	slog.New(slogx.NewLayoutHandler(&buf, &opts)).Info("\x1b[1mtext\x1b[0m", "n", 1)
	const want = "level=INFO \x1b[1mtext\x1b[0m n=1\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
