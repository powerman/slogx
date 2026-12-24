package slogtest

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/powerman/slogx"
)

// recorder saves records logged to its handler.
type recorder struct {
	handler slog.Handler

	mu      sync.Mutex
	entries []entry
}

func newRecorder() *recorder {
	r := &recorder{}
	r.handler = slogx.NewWrapHandler(slog.DiscardHandler, slogx.WrapHandlerConfig{
		Enabled: r.enabled,
		Handle:  r.handle,
	})
	return r
}

// Handler returns the handler which saves records.
// It saves records of every level, whatever level the code would log with a real handler.
func (r *recorder) Handler() slog.Handler { return r.handler }

// Snapshot returns the entries recorded so far.
// Entries are never modified, so it does not copy them.
func (r *recorder) Snapshot() []entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clip(r.entries)
}

func (*recorder) enabled(context.Context, slog.Level, *slogx.GroupOrAttrs, slog.Handler) bool {
	return true
}

func (r *recorder) handle(_ context.Context, rec slog.Record, goa *slogx.GroupOrAttrs, _ slog.Handler) error {
	rec = goa.Record(rec)

	// Values may log to this handler while they are resolved or printed,
	// so do it before the lock.
	attrs := make(attrValues)
	printed := slog.NewRecord(time.Time{}, rec.Level, rec.Message, 0)
	rec.Attrs(func(a slog.Attr) bool {
		a = printedAttr(a)
		attrs.Add(a)
		printed.AddAttrs(a)
		return true
	})
	line := render(printed)

	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = append(r.entries, entry{
		Num:   len(r.entries) + 1,
		Level: rec.Level,
		Msg:   rec.Message,
		Attrs: attrs,
		Line:  line,
	})
	return nil
}
