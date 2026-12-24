package slogtest_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"testing"

	"github.com/powerman/slogx"
	"github.com/powerman/slogx/slogtest"
)

// The code under test logs using the default logger with a handler from a context,
// so parallel tests can log to their own recorders.
// Set it once, e.g. in TestMain.
func init() {
	slogx.SetDefaultContextHandler(context.Background(), slog.DiscardHandler)
}

// exampleT stands for *testing.T: it prints failures instead of failing the example.
type exampleT struct{ testing.TB }

func (exampleT) Helper() {}

func (exampleT) Errorf(format string, args ...any) { fmt.Printf("FAIL: "+format+"\n", args...) }

func (exampleT) Logf(format string, args ...any) { fmt.Printf("LOG: "+format+"\n", args...) }

var errNotFound = errors.New("not found")

// fetch is the code under test.
func fetch(ctx context.Context, id int) error {
	ctx = slogx.ContextWith(ctx, "req.id", id)
	slog.WarnContext(ctx, "retry", "attempt", 2)
	var wg sync.WaitGroup
	wg.Go(func() { slog.InfoContext(ctx, "event B") })
	wg.Go(func() { slog.InfoContext(ctx, "event A") })
	wg.Wait()
	err := slogx.NewError(errNotFound, "table", "users")
	slog.ErrorContext(ctx, "failed", "err", err)
	return err
}

func Example() {
	t := exampleT{} // In a real test: t *testing.T or t := check.Must(tt).

	log := slogtest.NewLog(t)
	ctx, _ := slogx.NewContextHandler(context.Background(), log.Handler())
	_ = fetch(ctx, 7)

	log = log.WantWarn("retry", "attempt", 2)
	log.WantInfo("event A") // Records of goroutines in any order:
	log.WantInfo("event B") // both are checked from the same position.
	log.WantError("failed", "err", errNotFound, "table", "users", "req.id", 7).NoRecords()
	// Output:
}

// A failure shows the check, the reason
// (e.g. why the first record with a matching message doesn't match)
// and the records after the position of the check.
func Example_failure() {
	t := exampleT{}

	log := slogtest.NewLog(t)
	ctx, _ := slogx.NewContextHandler(context.Background(), log.Handler())
	slog.InfoContext(ctx, "retry", "attempt", 1)
	slog.WarnContext(ctx, "retry", "attempt", 2)

	log.WantWarn("retry", "attempt", 3)
	// Output:
	// FAIL: WantWarn("retry", "attempt", 3): record 1 "retry": level INFO, want WARN; attr attempt=1, want 3
	// records after 0:
	// 	1: level=INFO msg=retry attempt=1
	// 	2: level=WARN msg=retry attempt=2
}

// A group of records in any order before an anchor,
// e.g. a batch of goroutines, then "batch done".
func ExampleLog_SkippedRecords() {
	t := exampleT{}

	log := slogtest.NewLog(t)
	ctx, _ := slogx.NewContextHandler(context.Background(), log.Handler())
	slog.InfoContext(ctx, "processed", "id", 3)
	slog.WarnContext(ctx, "failed", "id", 2)
	slog.InfoContext(ctx, "processed", "id", 1)
	slog.InfoContext(ctx, "batch done")

	items := log.WantInfo("batch done").NoRecords().SkippedRecords()
	items.WantInfo("processed", "id", 1)
	items.WantInfo("processed", "id", 3)
	items.NextWarn("failed", "id", 2).NoWarn() // Exactly one warning among the items.
	// Output:
}

// Interleaved flows, e.g. concurrent requests, each checked strictly.
func ExampleLog_Filter() {
	t := exampleT{}

	log := slogtest.NewLog(t)
	ctx, _ := slogx.NewContextHandler(context.Background(), log.Handler())
	req1 := slogx.ContextWith(ctx, "req_id", 1)
	req2 := slogx.ContextWith(ctx, "req_id", 2)
	slog.InfoContext(req1, "started")
	slog.InfoContext(req2, "started")
	slog.WarnContext(req1, "db error")
	slog.InfoContext(req2, "finished")
	slog.InfoContext(req1, "finished")

	log.Filter("req_id", 1).NextInfo("started").NextWarn("db error").NextInfo("finished").NoRecords()
	log.Filter("req_id", 2).NoWarn()
	// Output:
}

// A branch on what happened, e.g. select over two ready channels.
func ExampleLog_IsNextInfo() {
	t := exampleT{}

	log := slogtest.NewLog(t)
	ctx, _ := slogx.NewContextHandler(context.Background(), log.Handler())
	slog.WarnContext(ctx, "job dropped", "id", 1)

	if log.IsNextInfo("job processed") {
		log.NextInfo("job processed", "id", 1)
	} else {
		log.NextWarn("job dropped", "id", 1)
	}
	// Output:
}

// A check of a not yet implemented behavior fails when it starts passing.
func ExampleLog_TODO() {
	t := exampleT{}

	log := slogtest.NewLog(t)
	ctx, _ := slogx.NewContextHandler(context.Background(), log.Handler())
	slog.InfoContext(ctx, "started")

	log.TODO().WantWarn("not implemented yet")
	// Output:
	// LOG: TODO: WantWarn("not implemented yet"): no record with a matching message
	// records after 0:
	// 	1: level=INFO msg=started
}
