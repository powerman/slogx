package slogtest_test

import (
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/powerman/check"

	"github.com/powerman/slogx"
)

// The last of attrs with the same key is checked.
func TestLog_Handler_sameKey(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.With("k", 1).Info("msg", "k", 2)
	log.Want("msg", "k", 2)
	t.Len(f.Take(), 0)
	log.Want("msg", "k", 1)
	t.Len(f.Take(), 1)

	// Only dotted keys matter, not how they are made.
	logger.Info("dotted", "a.b", 1, slog.Group("a", "b", 2))
	log.Want("dotted", "a.b", 2)
	t.Len(f.Take(), 0)
	log.Want("dotted", "a.b", 1)
	t.Len(f.Take(), 1)
}

// A group has no value with its own key, so it does not replace an attr with this key.
func TestLog_Handler_sameKeyGroup(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.Info("group last", "g", 5, slog.Group("g", "a", 1))
	logger.Info("group first", slog.Group("g", "a", 1), "g", 5)
	logger.Info("two groups", slog.Group("g", "a", 1), slog.Group("g", "b", 2))
	log.Want("group last", "g", 5, "g.a", 1)
	log.Want("group first", "g", 5, "g.a", 1)
	log.Want("two groups", "g.a", 1, "g.b", 2)
	t.Len(f.Take(), 0)
}

// valuerError is an error which is logged as v.
// Use a pointer: errors.Is needs a comparable error.
type valuerError struct {
	v   slog.Value
	err error // Wrapped.
}

func (*valuerError) Error() string          { return "valuer" }
func (e *valuerError) Unwrap() error        { return e.err }
func (e *valuerError) LogValue() slog.Value { return e.v }

// An error which is a LogValuer is checked as its LogValue, like any other LogValuer.
func TestLog_Handler_logValuerError(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	errAttrs := slogx.NewError(errA, "id", 1)
	errText := &valuerError{slog.StringValue("text"), errAttrs}
	errGroup := &valuerError{slog.GroupValue(slog.Int("code", 1)), errAttrs}
	errError := &valuerError{slog.AnyValue(errors.Join(errAttrs, errB)), nil}
	errCause := &valuerError{slog.GroupValue(slog.Any("cause", errAttrs)), nil}
	logger.Error("text", "err", errText)
	logger.Error("group", "err", errGroup)
	logger.WithGroup("g").Error("error", "err", errError)
	logger.Error("cause", "err", errCause)
	logger.Error("wrapped", "err", fmt.Errorf("w: %w", errGroup))
	logger.Error("attrs", "err", slogx.NewError(errGroup, "user", 7))
	logger.Error("attached", "err", slogx.NewError(errA, "cause", errGroup))

	log.Want("text", "err", errText, "err", "^text$", "err", slog.StringValue("text"))
	log.Want("group", "err", errGroup, "err.code", 1)
	log.Want("error", "g.err", errError, "g.err", errA, "g.err", "^a$", "g.id", 1, "g.err-2.err", errB)
	log.Want("cause", "err", errCause, "err.cause", errAttrs, "err.cause", errA, "err.id", 1)
	log.Want("wrapped", "err", "^w: valuer$", "err", errA, "id", 1)
	log.Want("attrs", "err", "^valuer$", "user", 7, "id", 1)
	log.Want("attached", "err", errA, "cause", errGroup, "cause.code", 1)
	t.Len(f.Take(), 0)

	log.Want("group", "err", ".*") // There is no value of the group itself.
	t.Match(f.Take()[0], `no attr err\n`)

	t.Equal(log.String(), ""+
		"level=ERROR msg=text err=text\n"+
		"level=ERROR msg=group err.code=1\n"+
		"level=ERROR msg=error g.id=1 g.err=a g.err-2.err=b\n"+
		"level=ERROR msg=cause err.id=1 err.cause=a\n"+
		"level=ERROR msg=wrapped id=1 err=\"w: valuer\"\n"+
		"level=ERROR msg=attrs user=7 id=1 err=valuer\n"+
		"level=ERROR msg=attached cause.code=1 err=a\n")
}

func TestLog_Handler_errorAttrs(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	errUser := slogx.NewError(errA, "user", 7)
	logger.Error("top", "err", errUser)
	logger.WithGroup("g").Error("group", "err", errUser)
	errJoin := errors.Join(errA, slogx.NewError(errB, "id", 1))
	logger.Error("join", "err", errJoin)

	log.Want("top", "user", 7, "err", "^a$", "err", errUser)
	log.Want("group", "g.user", 7, "g.err", "^a$", "g.err", errUser)
	log.Want("join", "err", "^a$", "err-2.err", "^b$", "err-2.id", 1, "err", errJoin)
	t.Len(f.Take(), 0)

	// Error wants match by errors.Is.
	log.Want("top", "err", errA)
	log.Want("join", "err", errA, "err-2.err", errB)
	log.Want("join", "err", errB) // The attr err holds the whole joined error.
	t.Len(f.Take(), 0)
	log.Want("top", "err", errB)
	log.Want("join", "err-2.err", errA)
	t.Len(f.Take(), 2)

	log.Want("top", "err.user", 7)
	log.Want("group", "g.err.user", 7)
	log.Want("join", "err", "b")
	t.Len(f.Take(), 3)

	t.Equal(log.String(), ""+
		"level=ERROR msg=top user=7 err=a\n"+
		"level=ERROR msg=group g.user=7 g.err=a\n"+
		"level=ERROR msg=join err=a err-2.id=1 err-2.err=b\n")
}

// An error attached to another error as an attr is processed by ErrorAttrs too.
func TestLog_Handler_errorAttrsNested(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	errCause := slogx.NewError(errB, "x", 1)
	logger.Error("attrs", "err", slogx.NewError(errA, "cause", errCause))
	logger.Error("join", "err", slogx.NewError(errA, "cause", errors.Join(errA, errCause)))
	logger.Error("group", "err", slogx.NewError(errA, slog.Group("g", "cause", errCause)))

	log.Want("attrs", "x", 1, "cause", "^b$", "cause", errB, "err", "^a$")
	log.Want("join", "cause", "^a$", "cause-2.x", 1, "cause-2.cause", "^b$", "err", "^a$")
	log.Want("group", "g.x", 1, "g.cause", "^b$", "err", "^a$")
	t.Len(f.Take(), 0)

	t.Equal(log.String(), ""+
		"level=ERROR msg=attrs x=1 cause=b err=a\n"+
		"level=ERROR msg=join cause=a cause-2.x=1 cause-2.cause=b err=a\n"+
		"level=ERROR msg=group g.x=1 g.cause=b err=a\n")
}

// An empty attr is ignored, like slog.TextHandler does.
func TestLog_Handler_emptyAttr(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.LogAttrs(t.Context(), slog.LevelInfo, "msg", slog.Attr{})
	log.Want("msg", "", "<nil>")
	t.Len(f.Take(), 1)
	t.Equal(log.String(), "level=INFO msg=msg\n")
}
