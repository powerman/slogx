package slogtest_test

import (
	"log/slog"
	"sync"
	"testing"

	"github.com/powerman/check"
)

func TestLog_Handler(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.Debug("debug")
	logger.Log(t.Context(), slog.LevelDebug-4, "trace")
	logger.With("w", 1).WithGroup("g").With("x", 2).Info("info",
		"k", "v", slog.Group("sub", "a", 3), slog.Group("", "inline", true))
	slog.New(log.WantDebug("debug").Handler()).Error("error") // Handler of any Log is the same.

	log.WantDebug("debug").
		WantLevel(slog.LevelDebug-4, "trace").
		WantInfo("info", "w", 1, "g.x", 2, "g.k", "v", "g.sub.a", 3, "g.inline", true).
		WantError("error").
		NoRecords()
	t.Len(f.Take(), 0)

	log.Want("info", "x", 2)
	log.Want("info", "g.w", 1)
	log.Want("info", "g.sub", "3")
	t.Len(f.Take(), 3)
}

// loggingValuer logs to its logger when it is resolved, and when its value is printed.
type loggingValuer struct{ logger *slog.Logger }

func (v loggingValuer) LogValue() slog.Value {
	v.logger.Info("resolved")
	return slog.AnyValue(loggingStringer(v))
}

type loggingStringer struct{ logger *slog.Logger }

func (s loggingStringer) String() string {
	s.logger.Info("printed")
	return "text"
}

// A value may log to the same handler while its record is logged.
func TestLog_Handler_reentrant(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.Info("msg", "k", loggingValuer{logger})
	log.Next("resolved").Next("printed").Want("msg", "k", "^text$").NoRecords()
	t.Len(f.Take(), 0)
}

// Records may be logged and checked by several goroutines at the same time.
func TestLog_Handler_concurrent(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	const count = 10
	logger, log, f := newLog()
	var wg sync.WaitGroup
	for id := range count {
		wg.Go(func() {
			logger.Info("msg", "id", id)
			log.Want("msg", "id", id)
		})
	}
	wg.Wait()
	t.Len(f.Take(), 0)
	for range count {
		log = log.Next("msg")
	}
	log.NoRecords()
	t.Len(f.Take(), 0)
}
