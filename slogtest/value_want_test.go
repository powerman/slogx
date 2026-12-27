package slogtest_test

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"syscall"
	"testing"
	"time"

	"github.com/powerman/check"

	"github.com/powerman/slogx"
)

type (
	ID     int64
	Status string
)

// A non-string want matches a value of the same type with the same text,
// an error want matches by errors.Is.
func TestLog_Want_typed(tt *testing.T) {
	tt.Parallel()

	tm := time.Date(2026, time.January, 2, 3, 4, 5, 6, time.UTC)
	tests := []struct {
		got   any
		want  any
		match bool
	}{
		{int32(1), 1, true},
		{1, int64(1), true},
		{uint(1), 1, false},
		{"1", 1, false},
		{1, 1.0, false},
		{1, uint(1), false},
		{1, 2, false},
		{1.5, 1.5, true},
		{true, true, true},
		{true, "true", true},
		{true, slog.StringValue("true"), false},
		{time.Second, time.Second, true},
		{time.Second, "1s", true},
		{time.Second, time.Minute, false},
		{tm, tm, true},
		{tm, tm.Add(1), false},
		{ID(1), 1, false},
		{ID(1), ID(1), true},
		{1, ID(1), false},
		{Status("ok"), Status("ok"), true},
		{"ok", Status("ok"), false},
		{Status("ok"), "ok", true},
		{[]int{1}, []int{1}, true},
		{[]int64{1}, []int{1}, false},
		{slog.StringValue("x"), "x", true},
		{nil, nil, true},
		{nil, (*int)(nil), false},
		{errA, errA, true},
		{errA, "a", true},
		{errA, errB, false},
		{fmt.Errorf("x: %w", errA), errA, true},
		{"a", errA, false},
	}
	for _, tc := range tests {
		tt.Run(fmt.Sprintf("%T(%v)~%T(%v)", tc.got, tc.got, tc.want, tc.want), func(tt *testing.T) {
			tt.Parallel()
			testWantAttr(tt, tc.got, tc.want, tc.match)
		})
	}
}

// otherError is an error of another type than errA, its text does not depend on the wrapped error.
type otherError struct {
	text string
	err  error // Wrapped.
}

func (e *otherError) Error() string { return e.text }
func (e *otherError) Unwrap() error { return e.err }

// An error want is compared by errors.Is with the logged error, a LogValuer is resolved first.
func TestLog_Want_error(tt *testing.T) {
	tt.Parallel()
	skipNilDereferenceOnWindows(tt)

	wrap := func(err error) error { return fmt.Errorf("w: %w", err) }
	var (
		sameText = errors.New("a")           //nolint:err113 // Another instance on purpose.
		notWrap  = fmt.Errorf("w: %v", errA) //nolint:err113,errorlint // Not wrapped on purpose.
		wrapA    = wrap(errA)
		attrsA   = slogx.NewError(errA, "id", 1)
		joinAB   = errors.Join(errA, errB)
		joinBA   = errors.Join(errB, attrsA)
		textV    = &valuerError{slog.StringValue("text"), errA}
		groupV   = &valuerError{slog.GroupValue(slog.Int("code", 1)), errA}
		errorV   = &valuerError{slog.AnyValue(attrsA), nil}
		causeV   = &valuerError{slog.GroupValue(slog.Any("cause", attrsA)), nil}
		wrapV    = wrap(groupV)
		notExist = &fs.PathError{Op: "open", Path: "/x", Err: syscall.ENOENT}
	)
	const differentInstances = " (different instances?)"
	tests := []struct {
		name     string
		got      any
		key      string
		want     any
		mismatch string // Empty if want matches.
	}{
		// Usual errors.
		{"same", errA, "err", errA, ""},
		{"wrapped", wrap(errA), "err", errA, ""},
		{"wrapped first", fmt.Errorf("%w: id=5", errA), "err", errA, ""},
		{"same wrapper", wrapA, "err", wrapA, ""},
		{"wrapped wrapper", wrap(wrapA), "err", wrapA, ""},
		{"new wrapper", wrap(errA), "err", wrap(errA), `attr err="w: a", want errors.Is "w: a"` + differentInstances},
		{"new error", errA, "err", sameText, `attr err=a, want errors.Is a` + differentInstances},
		{"wrapped, new error", wrap(errA), "err", sameText, `attr err="w: a", want errors.Is a` + differentInstances},
		{"other type", errA, "err", &otherError{"a", nil}, `attr err=a, want errors.Is a` + differentInstances},
		{"other text", errA, "err", errB, `attr err=a, want errors.Is b`},
		{"want wraps", errA, "err", wrapA, `attr err=a, want errors.Is "w: a"` + differentInstances},
		{"not wrapped", notWrap, "err", errA, `attr err="w: a", want errors.Is a` + differentInstances},
		{"hidden", &otherError{"failed", errA}, "err", errA, ""},
		{"similar text", io.ErrUnexpectedEOF, "err", io.EOF, `attr err="unexpected EOF", want errors.Is EOF` + differentInstances},
		{"method Is", notExist, "err", fs.ErrNotExist, ""},
		{"not error", "a", "err", errA, `attr err=a (String), want a (*errors.errorString)`},
		{"want not error", errA, "err", slog.StringValue("a"), `attr err=a (*errors.errorString), want a (String)`},
		// Nil errors.
		{"nil, same", error(nil), "err", error(nil), ""},
		{"nil, want error", error(nil), "err", errA, `attr err=<nil> (<nil>), want a (*errors.errorString)`},
		{"nil, want typed nil", error(nil), "err", (*otherError)(nil), `attr err=<nil> (<nil>), want <nil> (*slogtest_test.otherError)`},
		{"error, want nil", errA, "err", error(nil), `attr err=a (*errors.errorString), want <nil> (<nil>)`},
		{"not error, want nil", "a", "err", error(nil), `attr err=a (String), want <nil> (<nil>)`},
		// NewError.
		{"attrs, inner", attrsA, "err", errA, ""},
		{"attrs, same", attrsA, "err", attrsA, ""},
		{"attrs, wrapped", wrap(attrsA), "err", attrsA, ""},
		{"attrs, new", attrsA, "err", slogx.NewError(errA, "id", 1), `attr err=a, want errors.Is a` + differentInstances},
		{"attrs, new error", attrsA, "err", sameText, `attr err=a, want errors.Is a` + differentInstances},
		{"attrs, want wraps", errA, "err", attrsA, `attr err=a, want errors.Is a` + differentInstances},
		{"attrs, want not error", wrap(attrsA), "err", slog.StringValue("w: a"), `attr err="w: a" (slogx.errorNoAttrs), want "w: a" (String)`},
		// Join.
		{"join, first", joinAB, "err", errA, ""},
		{"join, second", joinAB, "err", errB, ""},
		{"join, second by own key", joinAB, "err-2.err", errB, ""},
		{"join, first by key of second", joinAB, "err-2.err", errA, `attr err-2.err=b, want errors.Is a`},
		{"join, new error", joinAB, "err", sameText, `attr err=a, want errors.Is a` + differentInstances},
		{"join, same", joinAB, "err", joinAB, ""},
		{"join, wrapped", wrap(joinAB), "err", joinAB, ""},
		{"join, new", joinAB, "err", errors.Join(errA, errB), `attr err=a, want errors.Is "a\nb"` + differentInstances},
		{"join, attrs, same", joinBA, "err", joinBA, ""},
		{"join, attrs, wrapped", wrap(joinBA), "err", joinBA, ""},
		{"join, attrs", joinBA, "err", attrsA, ""},
		{"join, attrs by own key", joinBA, "err-2.err", attrsA, ""},
		// LogValuer.
		{"text valuer, same", textV, "err", textV, ""},
		{"text valuer, inner", textV, "err", errA, `attr err=text (String), want a (*errors.errorString)`},
		{"text valuer, wrapped", wrap(textV), "err", textV, `attr err="w: valuer" (*fmt.wrapError), want text (String)`},
		{"group valuer, same", groupV, "err", groupV, ""},
		{"group valuer, inner", groupV, "err", errA, `no attr err`},
		{"group valuer, wrapped", wrapV, "err", groupV, `no attr err.code`},
		{"group valuer, attrs", slogx.NewError(groupV, "id", 1), "err", groupV, `no attr err.code`},
		{"group valuer, wrapped, inner", wrapV, "err", errA, ""},
		{"group valuer, same wrapper", wrapV, "err", wrapV, ""},
		{"error valuer, same", errorV, "err", errorV, ""},
		{"error valuer, inner", errorV, "err", errA, ""},
		{"valuer of group with error, same", causeV, "err", causeV, ""},
		{"valuer of group with error, by own key", causeV, "err.cause", errA, ""},
		{"valuer of group with error, inner", causeV, "err", errA, `no attr err`},
	}
	for _, tc := range tests {
		tt.Run(tc.name, func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)

			logger, log, f := newLog()
			logger.Error("msg", "err", tc.got)
			log.Want("msg", tc.key, tc.want)
			errs := f.Take()
			if tc.mismatch == "" {
				t.Len(errs, 0)
				return
			}
			t.Len(errs, 1)
			t.Contains(errs[0], `: record 1 "msg": `+tc.mismatch+"\n")
		})
	}
}

// A non-string want of a string gives an exact string.
func TestLog_Want_exactString(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.Info("msg", "k", "a+b")
	log.Want("msg", "k", slog.StringValue("a+b"))
	log.Want("msg", "k", slog.AnyValue("a+b"))
	t.Len(f.Take(), 0)
	log.Want("msg", "k", "a+b")
	log.Want("msg", "k", slog.StringValue("a"))
	t.Len(f.Take(), 2)

	logger.Info("named", "k", Status("a+b"))
	log.Want("named", "k", slog.StringValue("a+b"))
	t.Len(f.Take(), 1)
}
