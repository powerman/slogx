package slogx_test

import (
	"log/slog"
	"testing"

	"github.com/powerman/slogx"
)

// sinkAttr prevents the compiler from dropping the benchmarked result.
var sinkAttr slog.Attr

func BenchmarkLevelWord(b *testing.B) {
	attrs := []struct {
		name string
		attr slog.Attr
	}{
		{"debug", slog.Any(slog.LevelKey, slog.LevelDebug)},
		{"info", slog.Any(slog.LevelKey, slog.LevelInfo)},
		{"warn", slog.Any(slog.LevelKey, slog.LevelWarn)},
		{"error", slog.Any(slog.LevelKey, slog.LevelError)},
		{"debug-4", slog.Any(slog.LevelKey, slog.LevelDebug-4)},
		{"warn+2", slog.Any(slog.LevelKey, slog.LevelWarn+2)},
		{"other key", slog.String(slog.MessageKey, "msg")},
	}
	for _, a := range attrs {
		b.Run(a.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				sinkAttr = slogx.LevelWord(nil, a.attr)
			}
		})
	}
}
