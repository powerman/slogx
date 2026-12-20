package slogx

import (
	"log/slog"
	"strconv"
)

// ChainReplaceAttr returns a function suitable for using in [slog.HandlerOptions].ReplaceAttr
// which actually executes several such functions in a chain.
// All these functions will get same first arg, but second arg will be value returned by
// previous function in a chain.
//
// If one of chained functions will return zero [slog.Attr] or an attr with
// value of kind [slog.KindGroup] then it skips next functions in a chain and
// returns this attr.
func ChainReplaceAttr(fs ...func([]string, slog.Attr) slog.Attr) func([]string, slog.Attr) slog.Attr {
	if len(fs) == 0 {
		panic("arguments required")
	}

	return func(g []string, a slog.Attr) slog.Attr {
		for _, f := range fs {
			a = f(g, a)
			if a.Equal(slog.Attr{}) || a.Value.Kind() == slog.KindGroup {
				return a
			}
		}
		return a
	}
}

// LevelWord is a function for [slog.HandlerOptions].ReplaceAttr
// which outputs the built-in level as a lowercase word: "debug", "info", "warning", "error".
// Levels between them are output with an offset like [slog.Level.String] does,
// e.g. "warning+2" or "debug-4".
//
// It changes only a top-level attr with key [slog.LevelKey] and value of type [slog.Level],
// so a function called before it by [ChainReplaceAttr] can give custom levels their own names.
func LevelWord(groups []string, a slog.Attr) slog.Attr {
	if len(groups) > 0 || a.Key != slog.LevelKey {
		return a
	}
	level, ok := a.Value.Any().(slog.Level)
	if !ok {
		return a
	}
	return slog.String(slog.LevelKey, levelWord(level))
}

func levelWord(l slog.Level) string {
	switch {
	case l < slog.LevelInfo:
		return withOffset("debug", l-slog.LevelDebug)
	case l < slog.LevelWarn:
		return withOffset("info", l-slog.LevelInfo)
	case l < slog.LevelError:
		return withOffset("warning", l-slog.LevelWarn)
	default:
		return withOffset("error", l-slog.LevelError)
	}
}

// withOffset formats the offset by hand to make a single allocation:
// [strconv.Itoa] does not allocate for small non-negative numbers.
func withOffset(word string, offset slog.Level) string {
	switch {
	case offset == 0:
		return word
	case offset > 0:
		return word + "+" + strconv.Itoa(int(offset))
	default:
		return word + "-" + strconv.Itoa(int(-offset))
	}
}
