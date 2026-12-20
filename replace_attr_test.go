package slogx_test

import (
	"log/slog"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/powerman/check"

	"github.com/powerman/slogx"
	"github.com/powerman/slogx/internal/race"
)

func TestReplaceAttr(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	var (
		id     = "ID"
		userID = "UserID"

		checkGroups = func(g []string, a slog.Attr) slog.Attr {
			if len(g) != 0 {
				t.DeepEqual(g, []string{"g"})
			}
			return a
		}
		modifyAttrValue = func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == id {
				a.Value = slog.StringValue("REDACTED")
			}
			return a
		}
		modifyAttrKey = func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == id {
				a.Key = userID
			}
			return a
		}
		returnZeroAttr = func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		}
		modifyAttrTime = func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				a.Value = slog.AnyValue(time.Now().Round(time.Hour))
			}
			return a
		}
	)

	t.Panic(func() { slogx.ChainReplaceAttr() })

	fn := slogx.ChainReplaceAttr(checkGroups, modifyAttrValue, modifyAttrKey, returnZeroAttr, modifyAttrTime)
	t.DeepEqual(fn([]string{}, slog.Attr{Key: id, Value: slog.IntValue(325)}), slog.Attr{Key: userID, Value: slog.StringValue("REDACTED")})
	t.DeepEqual(fn([]string{"g"}, slog.Attr{Key: id, Value: slog.IntValue(325)}), slog.Attr{Key: userID, Value: slog.StringValue("REDACTED")})
	t.DeepEqual(fn([]string{}, slog.Attr{Key: slog.TimeKey, Value: slog.AnyValue(time.Now())}), slog.Attr{})
}

func TestLevelWord(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	level := func(l slog.Level) slog.Attr { return slog.Any(slog.LevelKey, l) }
	word := func(s string) slog.Attr { return slog.String(slog.LevelKey, s) }

	tests := []struct {
		groups []string
		attr   slog.Attr
		want   slog.Attr
	}{
		{nil, level(slog.LevelDebug), word("debug")},
		{nil, level(slog.LevelInfo), word("info")},
		{nil, level(slog.LevelWarn), word("warning")},
		{nil, level(slog.LevelError), word("error")},
		{nil, level(slog.LevelDebug - 4), word("debug-4")},
		{nil, level(slog.LevelDebug + 1), word("debug+1")},
		{nil, level(slog.LevelInfo + 2), word("info+2")},
		{nil, level(slog.LevelWarn + 3), word("warning+3")},
		{nil, level(slog.LevelError + 4), word("error+4")},
		{[]string{}, level(slog.LevelWarn), word("warning")},
		{[]string{"g"}, level(slog.LevelWarn), level(slog.LevelWarn)},
		{nil, slog.Any("lvl", slog.LevelWarn), slog.Any("lvl", slog.LevelWarn)},
		{nil, word("WARN"), word("WARN")},
		{nil, slog.Int(slog.LevelKey, 4), slog.Int(slog.LevelKey, 4)},
	}
	for _, tc := range tests {
		t.DeepEqual(slogx.LevelWord(tc.groups, tc.attr), tc.want, "%v %v", tc.groups, tc.attr)
	}

	const levelTrace = slog.LevelDebug - 4
	traceName := func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.LevelKey && a.Value.Any() == levelTrace {
			return word("trace")
		}
		return a
	}
	fn := slogx.ChainReplaceAttr(traceName, slogx.LevelWord)
	t.DeepEqual(fn(nil, level(levelTrace)), word("trace"))
	t.DeepEqual(fn(nil, level(levelTrace+1)), word("debug-3"))

	// Same as slog.Level.String except for case and "warning".
	levels := []slog.Level{math.MinInt, math.MinInt + 4, math.MaxInt - 7, math.MaxInt}
	for l := slog.LevelDebug - 20; l <= slog.LevelError+20; l++ {
		levels = append(levels, l)
	}
	for _, l := range levels {
		want := strings.Replace(strings.ToLower(l.String()), "warn", "warning", 1)
		t.DeepEqual(slogx.LevelWord(nil, level(l)), word(want), "level %d", int(l))
	}
}

// TestLevelWord_Allocs is not parallel:
// AllocsPerRun counts allocations of the whole process.
func TestLevelWord_Allocs(tt *testing.T) { //nolint:paralleltest // See above.
	if race.Enabled {
		tt.Skip("skipping test in race mode")
	}
	t := check.Must(tt)

	tests := []struct {
		level  slog.Level
		allocs float64
	}{
		{slog.LevelDebug, 0},
		{slog.LevelInfo, 0},
		{slog.LevelWarn, 0},
		{slog.LevelError, 0},
		{slog.LevelDebug - 4, 1},
		{slog.LevelWarn + 2, 1},
	}
	for _, tc := range tests {
		a := slog.Any(slog.LevelKey, tc.level)
		allocs := testing.AllocsPerRun(100, func() { sinkAttr = slogx.LevelWord(nil, a) })
		t.Equal(allocs, tc.allocs, "level %v", tc.level)
	}
}
