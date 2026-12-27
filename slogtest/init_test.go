package slogtest_test

import (
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"testing"

	"github.com/powerman/check"

	"github.com/powerman/slogx/slogtest"
)

var (
	errA = errors.New("a")
	errB = errors.New("b")
)

// fakeT records failures and logs of checks instead of failing the test.
type fakeT struct {
	testing.TB // Not used: satisfies the private method of testing.TB.

	Errs, Logs []string
	Calls      []trueCall // Used by fakeCheckT.
}

func (*fakeT) Helper()      {}
func (*fakeT) Name() string { return "fakeT" } // Used by check for statistics.

func (f *fakeT) Errorf(format string, args ...any) {
	f.Errs = append(f.Errs, fmt.Sprintf(format, args...))
}

func (f *fakeT) Logf(format string, args ...any) {
	f.Logs = append(f.Logs, fmt.Sprintf(format, args...))
}

// Take returns failures reported since the previous call.
func (f *fakeT) Take() []string {
	errs := f.Errs
	f.Errs = nil
	return errs
}

// trueCall is a call of fakeCheckT.True.
type trueCall struct {
	Cond bool
	Todo bool
	Msg  []any
}

// fakeCheckT has True like check, and TODO which returns its TODO variant.
type fakeCheckT struct {
	*fakeT

	todo bool
}

func newFakeCheckT() *fakeCheckT {
	return &fakeCheckT{fakeT: &fakeT{}}
}

func (f *fakeCheckT) True(cond bool, msg ...any) bool {
	f.Calls = append(f.Calls, trueCall{Cond: cond, Todo: f.todo, Msg: msg})
	return cond
}

func (f *fakeCheckT) TODO() *fakeCheckT {
	return &fakeCheckT{fakeT: f.fakeT, todo: true}
}

// newLog returns a logger to a new recorder, and its log which reports to the returned fakeT.
func newLog() (*slog.Logger, slogtest.Log, *fakeT) {
	f := &fakeT{}
	log := slogtest.NewLog(f)
	return slog.New(log.Handler()), log, f
}

// testWantAttr checks whether a logged attr with value got matches want.
func testWantAttr(tt *testing.T, got, want any, match bool) {
	tt.Helper()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.Info("msg", "k", got)
	log.Want("msg", "k", want)
	t.Equal(len(f.Take()) == 0, match)
}

// skipNilDereferenceOnWindows skips a test which recovers from a nil dereference,
// because on some CPUs Windows saves more data on the goroutine stack than Go reserves for it.
// This corrupts memory, so sometimes the process crashes later in an unrelated place.
// See https://go.dev/issue/81238.
func skipNilDereferenceOnWindows(tt *testing.T) {
	tt.Helper()
	if runtime.GOOS == "windows" && runtime.GOARCH == "amd64" {
		tt.Skip("nil dereference may corrupt memory on Windows")
	}
}
