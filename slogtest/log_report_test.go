package slogtest_test

import (
	"fmt"
	"log/slog"
	"testing"

	"github.com/powerman/check"

	"github.com/powerman/slogx/slogtest"
)

// Every check is reported by True of t, with one message.
func TestNewLog_withTrue(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	ft := newFakeCheckT()
	log := slogtest.NewLog(ft)
	slog.New(log.Handler()).Info("msg")
	log.Want("msg").NoRecords()
	log.Want("missing")
	log.TODO().Want("msg")
	t.Len(ft.Errs, 0)
	t.Len(ft.Logs, 0)

	calls := ft.Calls
	t.Len(calls, 4)
	for _, c := range calls {
		t.Len(c.Msg, 1)
	}
	t.True(calls[0].Cond)
	t.Equal(fmt.Sprint(calls[0].Msg...), "Want(\"msg\"): found record 1 \"msg\"\n"+
		"records after 0:\n\t1: level=INFO msg=msg")
	t.True(calls[1].Cond)
	t.Equal(fmt.Sprint(calls[1].Msg...), "NoRecords(): no records found\nrecords after 1: none")
	t.False(calls[2].Cond)
	t.Match(fmt.Sprint(calls[2].Msg...), `^Want\("missing"\): no record with a matching message\n`)
	t.True(calls[3].Cond)
	t.True(calls[3].Todo)
	t.Match(fmt.Sprint(calls[3].Msg...), `^Want\("msg"\): found record 1 "msg"\n`)
}

// Own inversion is used if t is passed as an interface:
// with True it prefixes messages too.
func TestNewLog_withTrueTODO(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	ft := newFakeCheckT()
	var tb testing.TB = ft
	log := slogtest.NewLog(tb).TODO()
	slog.New(log.Handler()).Info("msg")
	log.Want("msg")
	log.Want("missing")
	calls := ft.Calls
	t.Len(calls, 2)
	t.False(calls[0].Cond)
	t.True(calls[1].Cond)
	t.False(calls[0].Todo || calls[1].Todo)
	t.Match(fmt.Sprint(calls[0].Msg...), `^TODO check passed, remove TODO: Want\("msg"\): found record 1 "msg"\n`)
	t.Match(fmt.Sprint(calls[1].Msg...), `^TODO: Want\("missing"\): no record`)
}

// Own inversion with a plain TB fails passed checks and logs failed ones.
func TestLog_TODO_message(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	logger.Info("msg")
	log.TODO().Want("msg")
	log.TODO().Want("missing")
	log.TODO().Next("msg")
	t.DeepEqual(f.Errs, []string{
		"TODO check passed, remove TODO: Want(\"msg\"): found record 1 \"msg\"\n" +
			"records after 0:\n\t1: level=INFO msg=msg",
		"TODO check passed, remove TODO: Next(\"msg\"): found record 1 \"msg\"\n" +
			"records after 0:\n\t1: level=INFO msg=msg",
	})
	t.DeepEqual(f.Logs, []string{"TODO: Want(\"missing\"): no record with a matching message\n" +
		"records after 0:\n\t1: level=INFO msg=msg"})
}

func TestLog_failureMessages(tt *testing.T) {
	tt.Parallel()

	const dumpAll = "\n" + `records after 0:
	1: level=INFO msg=started req_id=1
	2: level=INFO msg=retry attempt=1 id=10
	3: level=WARN msg=retry attempt=2 err="open /x: no such file"
	4: level=ERROR msg=failed err=b`

	tests := []struct {
		name  string
		check func(slogtest.Log)
		want  string
	}{
		{
			"Want/noMessage",
			func(l slogtest.Log) { l.Want("missing") },
			`Want("missing"): no record with a matching message` + dumpAll,
		},
		{
			"Want/candidate",
			func(l slogtest.Log) {
				l.WantWarn("retry", "attempt", 3, "id", "1", "x", slog.StringValue("a b"))
			},
			`WantWarn("retry", "attempt", 3, "id", "1", "x", "a b"): record 2 "retry": ` +
				`level INFO, want WARN; attr attempt=1, want 3; attr id=10, want "1"; no attr x` + dumpAll,
		},
		{
			"WantLevel/afterPosition",
			func(l slogtest.Log) { l.Want("retry").WantLevel(slog.LevelInfo+2, "retry", "err", errA) },
			`WantLevel(INFO+2, "retry", "err", a): record 3 "retry": ` +
				`level WARN, want INFO+2; attr err="open /x: no such file" (String), want a (*errors.errorString)
records after 2:
	3: level=WARN msg=retry attempt=2 err="open /x: no such file"
	4: level=ERROR msg=failed err=b`,
		},
		{
			"Want/kind",
			func(l slogtest.Log) { l.Want("started", "req_id", uint(1)) },
			`Want("started", "req_id", 1): record 1 "started": attr req_id=1 (Int64), want 1 (Uint64)` + dumpAll,
		},
		{
			"Want/goType",
			func(l slogtest.Log) { l.Want("retry", "attempt", 2).Want("failed", "err", 1) },
			`Want("failed", "err", 1): record 4 "failed": attr err=b (*errors.errorString), want 1 (Int64)
records after 3:
	4: level=ERROR msg=failed err=b`,
		},
		{
			"Want/errorsIs",
			func(l slogtest.Log) { l.Want("retry", "attempt", 2).Want("failed", "err", errA) },
			`Want("failed", "err", a): record 4 "failed": attr err=b, want errors.Is a
records after 3:
	4: level=ERROR msg=failed err=b`,
		},
		{
			"Next/notNext",
			func(l slogtest.Log) { l.Next("retry") },
			`Next("retry"): next record 1 "started": message doesn't match` + dumpAll,
		},
		{
			"NextWarn/level",
			func(l slogtest.Log) { l.Want("retry", "attempt", 2).NextWarn("failed") },
			`NextWarn("failed"): next record 4 "failed": level ERROR, want WARN
records after 3:
	4: level=ERROR msg=failed err=b`,
		},
		{
			"NextLevel/noNext",
			func(l slogtest.Log) { l.Want("failed").NextLevel(slog.LevelDebug, "x") },
			`NextLevel(DEBUG, "x"): no next record at DEBUG and above
records after 4: none`,
		},
		{
			"NoWarn",
			func(l slogtest.Log) { l.NoWarn() },
			`NoWarn(): unwanted record 3 "retry"` + dumpAll,
		},
		{
			"NoLevel",
			func(l slogtest.Log) { l.NoLevel(slog.LevelError) },
			`NoLevel(ERROR): unwanted record 4 "failed"` + dumpAll,
		},
		{
			"view/filter",
			func(l slogtest.Log) { l.Filter("id", 10, "attempt", "1").NoRecords() },
			`NoRecords(): unwanted record 2 "retry"
view: filter id=10 attempt="1"
records after 0:
	2: level=INFO msg=retry attempt=1 id=10`,
		},
		{
			"view/bounds",
			func(l slogtest.Log) { l.Want("started").Want("failed").SkippedRecords().NoInfo() },
			`NoInfo(): unwanted record 2 "retry"
view: records 2..3
records after 1:
	2: level=INFO msg=retry attempt=1 id=10
	3: level=WARN msg=retry attempt=2 err="open /x: no such file"`,
		},
		{
			"view/empty",
			func(l slogtest.Log) { l.Filter("req_id", 1).Want("started").SkippedRecords().Want("x") },
			`Want("x"): no record with a matching message
view: no records, filter req_id=1
records after 0: none`,
		},
	}
	for _, tc := range tests {
		tt.Run(tc.name, func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)
			logger, log, f := newLog()
			logger.Info("started", "req_id", 1)
			logger.Info("retry", "attempt", 1, "id", 10)
			logger.Warn("retry", "attempt", 2, "err", "open /x: no such file")
			logger.Error("failed", "err", errB)
			tc.check(log)
			t.DeepEqual(f.Errs, []string{tc.want})
		})
	}
}
