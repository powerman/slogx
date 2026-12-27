package slogx_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"testing"

	"github.com/powerman/slogx"
)

func TestStackHandlerLevelAndSource(t *testing.T) {
	for _, tc := range []struct {
		level slog.Level
		want  bool
	}{
		{slog.LevelDebug, true},
		{slog.LevelInfo, true},
		{slog.LevelWarn, false},
		{slog.LevelError, false},
	} {
		t.Run(tc.level.String(), func(t *testing.T) {
			var buf bytes.Buffer
			sink := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
			logger := slog.New(slogx.NewStackHandler(sink, slogx.StackHandlerConfig{MaxLevel: slog.LevelInfo}))
			_, _, line, _ := runtime.Caller(0)
			logger.Log(t.Context(), tc.level, "message")
			got := readStackRecord(t, &buf)
			stack, present := got[slogx.StackKey].(string)
			if present != tc.want {
				t.Fatalf("stack presence = %v, want %v", present, tc.want)
			}
			if present {
				lines := strings.Split(stack, "\n")
				want := fmt.Sprintf("stack_handler_test.go:%d ", line+1)
				if len(lines) < 3 || !strings.Contains(lines[2], want) {
					t.Errorf("first stack frame does not contain %q: %q", want, stack)
				}
			}
		})
	}
}

func TestStackHandlerGroupsAndExistingStack(t *testing.T) {
	var buf bytes.Buffer
	sink := slog.NewJSONHandler(&buf, nil)
	logger := slog.New(slogx.NewStackMiddleware(slogx.StackHandlerConfig{})(sink)).
		With("service", "worker").WithGroup("job").With("id", "abc")
	logger.Info("message", "attempt", 1)
	got := readStackRecord(t, &buf)
	job, ok := got["job"].(map[string]any)
	if !ok || job["id"] != "abc" || job["attempt"] != float64(1) || got["service"] != "worker" {
		t.Fatalf("group or attrs lost: %v", got)
	}
	if _, ok := got[slogx.StackKey].(string); !ok {
		t.Errorf("missing top-level stack: %v", got)
	}

	for _, stack := range []slog.Attr{slogx.Stack, slogx.ErrorStack()} {
		buf.Reset()
		logger.Info("explicit", stack)
		explicit := readStackRecord(t, &buf)
		job, ok := explicit["job"].(map[string]any)
		if !ok || job[slogx.StackKey] == nil {
			t.Fatalf("missing explicit stack: %v", explicit)
		}
		if _, ok := explicit[slogx.StackKey]; ok {
			t.Errorf("added a duplicate stack: %v", explicit)
		}
	}
}

func readStackRecord(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("decode record: %v", err)
	}
	return got
}
