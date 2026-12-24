package slogtest_test

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"testing"

	"github.com/powerman/check"

	"github.com/powerman/slogx/slogtest"
)

const levelNotice = slog.LevelInfo + 2

// logLevels logs a record at each level (and a custom one) with message as the level.
func logLevels(logger *slog.Logger) {
	ctx := context.Background()
	for _, level := range []slog.Level{slog.LevelDebug, slog.LevelInfo, levelNotice, slog.LevelWarn, slog.LevelError} {
		logger.Log(ctx, level, level.String())
	}
}

func TestLog_String(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, _ := newLog()
	t.Equal(log.String(), "")
	logger.Info("first", "time", 1, "s", "a b")
	logger.Warn("second", "req_id", 2)
	t.Equal(log.String(), "level=INFO msg=first time=1 s=\"a b\"\nlevel=WARN msg=second req_id=2\n")
	t.Equal(log.Want("first").String(), "level=WARN msg=second req_id=2\n")
	t.Equal(log.Filter("req_id", 1).String(), "")
}

func TestLog_TODO(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.Info("msg")
	todo := log.TODO()
	todo.Want("missing")
	todo.TODO().Want("missing") // Idempotent.
	todo.Filter("k", 1).Want("msg")
	t.Len(f.Take(), 0)
	t.Len(f.Logs, 3)
	todo.Want("msg").NoRecords().SkippedRecords().Want("missing") // Inherited.
	t.Len(f.Take(), 2)
	t.Len(f.Logs, 4)
	log.Want("msg")
	t.Len(f.Take(), 0)
}

// TODO uses TODO of t if its type has it.
func TestLog_TODO_ofT(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	ft := newFakeCheckT()
	log := slogtest.NewLog(ft)
	slog.New(log.Handler()).Info("msg")
	log.TODO().Want("msg")
	log.TODO().Want("missing")
	log.TODO().TODO().Want("msg").Want("missing")
	log.Want("msg")
	calls := ft.Calls
	t.Len(calls, 5)
	for i, want := range []trueCall{
		{Cond: true, Todo: true},
		{Cond: false, Todo: true},
		{Cond: true, Todo: true},
		{Cond: false, Todo: true},
		{Cond: true, Todo: false},
	} {
		t.Equal(calls[i].Cond, want.Cond, i)
		t.Equal(calls[i].Todo, want.Todo, i)
	}
	t.Len(ft.Errs, 0)
	t.Len(ft.Logs, 0)
}

// TODO of a real check works, including legacy check.C (in a subprocess, because it fails).
func TestLog_TODO_check(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	ft := &fakeT{}
	log := slogtest.NewLog(check.New(ft))
	slog.New(log.Handler()).Info("msg")
	log.TODO().Want("missing")
	t.Len(ft.Take(), 0)
	log.TODO().Want("msg")
	errs := ft.Take()
	t.Len(errs, 1)
	t.Match(errs[0], `(?s)^Want\("msg"\): found record 1 "msg"\n.*Checker:\s+\S*TODO True`)

	var tb testing.TB = check.New(ft)
	log = slogtest.NewLog(tb)
	slog.New(log.Handler()).Info("msg")
	log.TODO().Want("missing")
	t.Len(ft.Take(), 0)
	log.TODO().Want("msg")
	errs = ft.Take()
	t.Len(errs, 1)
	t.Match(errs[0], `(?s)^TODO check passed, remove TODO: Want\("msg"\): found record 1.*Checker:\s+\S*True`)
	t.NotMatch(errs[0], `TODO True`)

	if testing.Short() {
		t.Skip("subprocess")
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLog_TODO_checkC$", "-test.v")
	cmd.Env = append(os.Environ(), "SLOGTEST_CHILD=1")
	out, err := cmd.CombinedOutput()
	t.NotNil(err)
	t.Match(string(out), `(?m)^\s+--- FAIL: TestLog_TODO_checkC/pass `)
	t.Match(string(out), `(?m)^\s+--- PASS: TestLog_TODO_checkC/fail `)
	t.Match(string(out), `(?s)Want\("msg"\): found record 1.*Checker:\s+\S*TODO True`)
}

//nolint:paralleltest // Run only as a subprocess of TestLog_TODO_check.
func TestLog_TODO_checkC(tt *testing.T) {
	if os.Getenv("SLOGTEST_CHILD") == "" {
		tt.Skip("subprocess of TestLog_TODO_check")
	}
	for _, msg := range []string{"pass", "fail"} {
		tt.Run(msg, func(tt *testing.T) {
			log := slogtest.NewLog(check.T(tt))
			slog.New(log.Handler()).Info("msg")
			if msg == "pass" {
				log.TODO().Want("msg")
			} else {
				log.TODO().Want("missing")
			}
		})
	}
}

func TestLog_SkippedRecords(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.Info("a", "id", 1)
	logger.Warn("b", "id", 2)
	logger.Info("a", "id", 3)
	logger.Info("done")

	t.Equal(log.SkippedRecords().String(), "")
	t.Equal(log.Filter("id", 1).SkippedRecords().String(), "")
	t.Equal(log.Want("missing").SkippedRecords().String(), "")
	t.Len(f.Take(), 1)
	t.Equal(log.Want("a").SkippedRecords().String(), "")

	items := log.WantInfo("done").NoRecords().SkippedRecords()
	logger.Info("a", "id", 4) // Invisible: after the bounds.
	items.WantInfo("a", "id", 3)
	items.WantInfo("a", "id", 1)
	items.NextWarn("b", "id", 2).NoWarn()
	items.Want("b").Want("a", "id", 3).NoRecords()
	t.Len(f.Take(), 0)
	items.Want("a", "id", 4)
	items.Want("done")
	t.Len(f.Take(), 2)

	nested := items.Want("a", "id", 3).SkippedRecords()
	t.Equal(nested.String(), "level=INFO msg=a id=1\nlevel=WARN msg=b id=2\n")
	t.Equal(nested.Want("b").SkippedRecords().String(), "level=INFO msg=a id=1\n")
	t.Equal(nested.Want("b").String(), "")
	t.Equal(items.Want("a", "id", 1).Want("a").SkippedRecords().String(), "level=WARN msg=b id=2\n")
	t.Equal(items.NextInfo("a").SkippedRecords().String(), "")
	t.Equal(items.NextInfo("a").NextWarn("b").SkippedRecords().String(), "")
	t.Equal(items.Next("a").Next("b").Next("a").SkippedRecords().String(), "")
	t.Equal(items.Want("a", "id", 3).SkippedRecords().SkippedRecords().String(), "")
	t.Len(f.Take(), 0)
}

func TestLog_Filter(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	req1 := logger.With("req_id", 1)
	req2 := logger.With("req_id", 2, "user", "bob")
	req1.Info("started")
	req2.Info("started")
	req2.Info("finished")
	req1.Warn("db error")
	logger.Info("unrelated")
	req1.Info("finished")

	log.Filter("req_id", 1).NextInfo("started").NextWarn("db error").NextInfo("finished").NoRecords()
	log.Filter("req_id", 2).NoWarn()
	log.Filter("req_id", 2).Filter("user", "bob").Next("started").Next("finished").NoRecords()
	t.Len(f.Take(), 0)
	log.Filter("req_id", 2, "user", "alice").Want("started")
	log.Filter("req_id", 1).Want("unrelated")
	t.Len(f.Take(), 2)

	// Filters of derived views are independent.
	req1Log := log.Filter("req_id", 1)
	byBob := req1Log.Filter("user", "bob")
	byID := req1Log.Filter("missing", 1)
	t.Equal(byBob.String(), "")
	t.Equal(byID.String(), "")
	t.Equal(req1Log.Filter().String(), req1Log.String())

	// Combines with SkippedRecords.
	t.Equal(log.Want("unrelated").SkippedRecords().Filter("req_id", 2).String(),
		"level=INFO msg=started req_id=2 user=bob\nlevel=INFO msg=finished req_id=2 user=bob\n")
	t.Equal(log.Filter("req_id", 1).Want("started").Want("finished").SkippedRecords().String(),
		"level=WARN msg=\"db error\" req_id=1\n")
	t.Len(f.Take(), 0)
}

// Filter matches values like Want: a typed want checks the type.
func TestLog_Filter_typed(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, _ := newLog()
	logger.Info("int", "id", 1)
	logger.Info("string", "id", "1")
	t.Equal(log.Filter("id", 1).String(), "level=INFO msg=int id=1\n")
	t.Equal(log.Filter("id", "1").String(), "level=INFO msg=int id=1\nlevel=INFO msg=string id=1\n")
}

func TestLog_Want(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logLevels(logger)

	// Want ignores the level, others check it.
	log.Want("WARN")
	log.WantLevel(slog.LevelWarn, "WARN")
	log.WantLevel(levelNotice, "INFO\\+2")
	log.WantDebug("DEBUG")
	log.WantInfo("^INFO$")
	log.WantWarn("WARN")
	log.WantError("ERROR")
	t.Len(f.Take(), 0)
	log.WantLevel(slog.LevelWarn, "ERROR")
	log.WantDebug("INFO")
	log.WantInfo("WARN")
	log.WantWarn("ERROR")
	log.WantError("DEBUG")
	t.Len(f.Take(), 5)

	// A chain moves forward, two checks from the same position = any order.
	log = log.Want("INFO")
	log.Want("WARN")
	log.Want("INFO\\+2")
	log.Want("DEBUG")
	t.Len(f.Take(), 1)
	// A failed check doesn't move.
	log = log.Want("DEBUG").Want("WARN")
	t.Len(f.Take(), 1)
	log.NoLevel(slog.LevelWarn)
	t.Len(f.Take(), 1)
}

func TestLog_Next(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logLevels(logger)

	log.Next("DEBUG").Next("^INFO$").Next("INFO\\+2").Next("WARN").Next("ERROR").NoRecords()
	log.NextDebug("DEBUG")
	log.NextInfo("^INFO$")
	log.NextLevel(levelNotice, "INFO\\+2") // Ignores preceding Debug and Info.
	log.NextWarn("WARN")                   // Ignores preceding Info+2.
	log.NextError("ERROR")
	log.Want("INFO\\+2").NextWarn("WARN")
	t.Len(f.Take(), 0)

	log.Next("INFO")               // Not next.
	log.NextInfo("INFO\\+2")       // Info+2 counts as "Info and above".
	log.NextWarn("ERROR")          // Not exactly Warn.
	log.NextError("WARN")          // Ignores Warn, the next Error doesn't match.
	log.NextInfo("^INFO$", "x", 1) // Next, but attrs don't match.
	t.Len(f.Take(), 5)

	// A failed Next doesn't move.
	log = log.Next("INFO").Next("DEBUG")
	t.Len(f.Take(), 1)
	t.Equal(log.String(), "level=INFO msg=INFO\nlevel=INFO+2 msg=INFO+2\nlevel=WARN msg=WARN\nlevel=ERROR msg=ERROR\n")
	t.Equal(log.Want("missing").String(), log.String())
	t.Len(f.Take(), 1)
}

func TestLog_NoRecords(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	log.NoRecords().NoError()
	t.Len(f.Take(), 0)
	logLevels(logger)

	log.Want("INFO\\+2").NoLevel(slog.LevelError + 1)
	log.Want("ERROR").NoDebug()
	log.Want("ERROR").NoWarn()
	log.Want("ERROR").NoRecords()
	t.Len(f.Take(), 0)

	log.NoRecords()
	log.NoDebug()
	log.NoInfo()
	log.NoLevel(levelNotice)
	log.NoWarn()
	log.NoError()
	t.Len(f.Take(), 6)

	// Returns the same Log.
	found := log.Want("INFO")
	t.Equal(found.NoDebug().String(), found.String())
	t.Equal(found.NoDebug().SkippedRecords().String(), "level=DEBUG msg=DEBUG\n")
	t.Len(f.Take(), 2)
}

func TestLog_Has(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logLevels(logger)
	logger.Info("x", "id", 1)

	t.True(log.Has("WARN"))
	t.True(log.Has("x", "id", 1))
	t.False(log.Has("x", "id", 2))
	t.False(log.Want("x").Has("WARN"))
	t.True(log.HasLevel(levelNotice, `INFO\+2`))
	t.False(log.HasLevel(slog.LevelWarn, "INFO"))
	t.True(log.HasDebug("DEBUG"))
	t.True(log.HasInfo("x"))
	t.True(log.HasWarn("WARN"))
	t.True(log.HasError("ERROR"))
	t.False(log.HasDebug("INFO"))
	t.False(log.HasInfo("DEBUG"))
	t.False(log.HasWarn("INFO"))
	t.False(log.HasError("WARN"))
	t.True(log.TODO().Has("WARN"))
	t.False(log.TODO().Has("missing"))
	t.Len(f.Take(), 0)
	t.Len(f.Logs, 0)
}

func TestLog_IsNext(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logLevels(logger)

	t.True(log.IsNext("DEBUG"))
	t.False(log.IsNext("INFO"))
	t.True(log.IsNextLevel(levelNotice, `INFO\+2`))
	t.False(log.IsNextLevel(levelNotice, "WARN"))
	t.True(log.IsNextDebug("DEBUG"))
	t.True(log.IsNextInfo("INFO"))
	t.False(log.IsNextInfo("WARN"))
	t.True(log.IsNextWarn("WARN"))
	t.False(log.IsNextWarn("ERROR"))
	t.True(log.IsNextError("ERROR"))
	t.False(log.IsNextDebug("INFO"))
	t.True(log.TODO().IsNext("DEBUG"))
	t.False(log.TODO().IsNext("ERROR"))
	t.Len(f.Take(), 0)
	t.Len(f.Logs, 0)
}
