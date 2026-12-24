package slogtest_test

import (
	"log/slog"
	"testing"

	"github.com/powerman/check"
)

type valuer struct{ v *int }

func (v valuer) LogValue() slog.Value { return slog.IntValue(*v.v) }

// A LogValuer is resolved when the record is logged.
func TestLog_Handler_logValuer(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	n := 1
	logger.Info("msg", "n", valuer{&n})
	n = 2
	log.Want("msg", "n", 1)
	t.Len(f.Take(), 0)
	t.Equal(log.String(), "level=INFO msg=msg n=1\n")
}

// Checks and messages see a value as it was when the record was logged.
func TestLog_Handler_changedValue(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	ids := []int{1}
	logger.Info("msg", "ids", ids)
	ids[0] = 2
	log.Want("msg", "ids", []int{1})
	t.Len(f.Take(), 0)
	t.Equal(log.String(), "level=INFO msg=msg ids=[1]\n")
}

type counter struct{ calls *int }

func (c counter) LogValue() slog.Value {
	*c.calls++
	return slog.IntValue(*c.calls)
}

// Checks and messages see the same value of a LogValuer, which returns a new value every time.
func TestLog_Handler_logValuerOnce(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	calls := 0
	logger.Info("msg", "n", counter{&calls}, slog.Group("g", "n", counter{&calls}))
	log.Want("msg", "n", 1, "g.n", 2)
	t.Len(f.Take(), 0)
	t.Equal(log.String(), "level=INFO msg=msg n=1 g.n=2\n")
	t.Equal(calls, 2)
}
