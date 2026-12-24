package slogtest

import (
	"context"
	"log/slog"
	"runtime"
	"slices"
	"strings"

	"github.com/powerman/slogx"
)

// callerName returns the name of a function or a method without its package and type.
// Like for [runtime.Caller], skip 0 is the caller of callerName, 1 is the caller of that caller.
func callerName(skip int) string {
	const ownFrames = 2 // runtime.Callers and callerName.
	var pc [1]uintptr
	runtime.Callers(ownFrames+skip, pc[:])
	frame, _ := runtime.CallersFrames(pc[:]).Next() // Like runtime.Caller, handles inlining.
	return frame.Function[strings.LastIndexByte(frame.Function, '.')+1:]
}

// render returns rec as [slog.TextHandler] prints it, without the trailing "\n".
// The rec must have no time.
func render(rec slog.Record) string {
	var b strings.Builder
	_ = slog.NewTextHandler(&b, nil).Handle(context.Background(), rec)
	return strings.TrimSuffix(b.String(), "\n")
}

//nolint:gochecknoglobals // Const.
var errorAttrs = slogx.ErrorAttrs(slogx.InlineSubErrorAttrs())

// printedAttr returns a as a handler with errorAttrs prints it:
// with resolved values and with attrs of errors.
func printedAttr(a slog.Attr) slog.Attr {
	a.Value = a.Value.Resolve()
	a = errorAttrs(nil, a) // With InlineSubErrorAttrs the result does not depend on groups.
	if a.Value.Kind() == slog.KindGroup {
		group := a.Value.Group()
		attrs := make([]slog.Attr, len(group))
		for i := range group {
			attrs[i] = printedAttr(group[i])
		}
		a.Value = slog.GroupValue(attrs...)
	}
	return a
}

// walkValues calls f with the dotted key and the resolved value of a,
// or of each attr of its group and of nested groups.
// Empty attrs are ignored, like handlers do.
func walkValues(groups []string, a slog.Attr, f func(key string, v slog.Value)) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	if a.Value.Kind() != slog.KindGroup {
		f(dottedKey(groups, a.Key), a.Value)
		return
	}
	groups = subgroup(groups, a.Key)
	for _, ga := range a.Value.Group() {
		walkValues(groups, ga, f)
	}
}

// subgroup returns groups of attrs of the group with the key: a group with an empty key is inlined.
func subgroup(groups []string, key string) []string {
	if key == "" {
		return groups
	}
	return append(slices.Clip(groups), key)
}

func dottedKey(groups []string, key string) string {
	return strings.Join(append(slices.Clip(groups), key), ".")
}
