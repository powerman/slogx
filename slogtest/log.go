package slogtest

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
)

// Log checks records logged to its [Log.Handler].
//
// A Log is a position in the records: checks look only at records after it,
// including records logged after the Log was obtained.
// A successful Want* or Next* returns a Log positioned after the found record,
// a failed check returns its Log unchanged.
// Methods never modify their Log,
// so a test may keep a Log in a variable and run several checks from the same position.
//
// A Log may be a view which hides some records from checks:
// see [Log.SkippedRecords] and [Log.Filter].
// Logs returned by methods of a view keep the view.
//
// A level in the name of a method (e.g. WantWarn) or in the arg of a …Level method
// means for Want* and Has* that the record must have exactly this level
// (Want and Has accept any level).
// Next*, IsNext* and No* see only records at the level and above,
// as a handler at this level does:
// [Log.NextWarn] skips Info records and fails on an Error record,
// [Log.NoWarn] fails on Warn and Error records.
//
// A msg is a regexp which matches a part of the message of a record
// surrounded by whitespace or the edges of the message:
// "retry" matches "retry" and "retry later", but not "retrying";
// "^retry$" matches only "retry".
// An empty msg matches any message.
//
// Args are pairs of a key and a want of the value of the attr with this key.
// A key of an attr in a group is dotted ("req.id"); groups with an empty key are inlined.
// If a record has several attrs with the same dotted key, the last one is checked.
// What a want checks depends on its type:
//   - A string is a regexp which matches a part of the text of the value like a msg,
//     whatever the type of the value is.
//   - An empty string matches only an empty text, use ".*" for any value.
//   - An error matches an error by [errors.Is].
//   - An [slog.LogValuer] is a want of its LogValue, even if it is also an error.
//     So [errors.Is] is not used to match it.
//   - A group ([slog.GroupValue], or an [slog.LogValuer] which returns it)
//     is a want of each attr in it:
//     a want of "u" which is a group with the attr id=1 is the same as "u.id", 1.
//     Other attrs of the logged group are ignored.
//     Strings in a group are exact, not regexps.
//   - A want of any other type matches a value of the same [slog.Kind] with the same text.
//     For [slog.KindAny] the Go type must be the same too,
//     but the text may be the same for different values:
//     []string{"a b"} matches []string{"a", "b"}, because both texts are "[a b]".
//     All signed ints are KindInt64, but values of named types (type ID int64) are KindAny.
//     Use [slog.StringValue] for an exact string.
//
// The text of a value is [slog.Value.String] of the value resolved when the record was logged.
// For example, a record logged by
//
//	err := fmt.Errorf("load config: %w", ErrNotFound) // ErrNotFound is "not found".
//	slog.Info("done", "n", 10, "status", "not ok", "err", err, "dur", time.Second)
//
// matches these args:
//
//	"n", 10            // The same kind and text.
//	"n", int8(10)      // Also KindInt64.
//	"n", "10"          // A string doesn't check the type.
//	"status", "ok"     // A word of the text "not ok".
//	"err", ErrNotFound // The value wraps ErrNotFound.
//	"err", "not found" // Words at the end of the text "load config: not found".
//	"dur", time.Second // The same kind and text.
//	"dur", "1s"        // The text of the value.
//
// and doesn't match these:
//
//	"n", "1"                       // Followed by "0" instead of whitespace or the end.
//	"n", uint(10)                  // KindUint64.
//	"n", 10.0                      // KindFloat64.
//	"status", "^ok$"               // Not the whole text.
//	"err", "load config"           // Followed by ":" instead of whitespace or the end.
//	"err", errors.New("not found") // Another error with the same text.
//	"dur", 1000000000              // KindInt64.
//
// Errors in attrs are processed by [github.com/powerman/slogx.ErrorAttrs]
// with [github.com/powerman/slogx.InlineSubErrorAttrs]:
// attrs attached to an error by [github.com/powerman/slogx.NewError]
// are checked as attrs next to the error ("user", not "err.user"),
// an error want does not check them.
// Errors of [errors.Join] are split: "err" has the text of the first error,
// "err-2.err" etc. have the text of others,
// but an error want still matches "err" by any of them:
// ErrB matches "err" of a join of ErrA and ErrB.
//
// Invalid args panic: an odd number, a non-string key (e.g. an [slog.Attr]), an invalid regexp
// or an empty group.
type Log struct {
	t       testing.TB
	todoTB  func() testing.TB // TODO of the original t, if it has one.
	invert  bool              // Own inversion of checks, used if todoTB is nil.
	rec     *recorder
	bounds  *numRange // The view has only these records, nil for all, including future ones.
	filters attrWants // Visible records must match all.
	pos     int       // Checks look only at records with entry.Num > pos.
	skipped numRange  // Not empty only if l was returned by a successful Want* or Next*.
}

// NewLog returns a Log with no records yet.
// Checks of the returned Log and of Logs derived from it report failures to t.
//
// If t has method True(cond bool, msg ...any) bool (e.g. [github.com/powerman/check.TB]),
// every check is reported by it, so Must and statistics of check work.
// [Log.TODO] uses method TODO of t, if T is a type which has it (e.g. *check.TB, not [testing.TB]).
func NewLog[T testing.TB](t T) Log {
	l := Log{
		t:   t,
		rec: newRecorder(),
	}
	if tt, ok := any(t).(interface{ TODO() T }); ok {
		l.todoTB = func() testing.TB { return tt.TODO() }
	}
	return l
}

// Handler returns the handler which saves records for checks of every Log derived from NewLog.
// It saves records of every level, whatever level the code would log with a real handler.
// Attrs and groups added by WithAttrs and WithGroup are checked as attrs of records.
func (l Log) Handler() slog.Handler { return l.rec.Handler() }

// String returns records after l, which checks of l see,
// as [slog.TextHandler] prints them without time.
// Failure messages of checks show records the same way.
func (l Log) String() string {
	var b strings.Builder
	for _, e := range l.visible() {
		b.WriteString(e.Line)
		b.WriteByte('\n')
	}
	return b.String()
}

// TODO returns l whose checks, and checks of every Log derived from it, are TODO checks:
// a TODO check which fails doesn't fail the test (it's only logged),
// and a TODO check which passes fails the test.
// It's a way to keep a check of a not yet implemented behavior,
// which fails when it starts passing.
// TODO of a Log returned by TODO changes nothing.
// Has* and IsNext* don't report anything, so TODO doesn't affect them.
func (l Log) TODO() Log {
	if l.todoTB != nil {
		l.t = l.todoTB()
	} else {
		l.invert = true
	}
	return l
}

// SkippedRecords returns a view of records which the check which returned l has skipped:
// from the position of the check to the record it found, excluding the found record.
// The view is positioned before them and shows no records logged later.
// It's empty unless l was returned by a successful Want* or Next*.
//
// Use it to check records in any order before an anchor record,
// e.g. records of a batch of goroutines before "batch done".
func (l Log) SkippedRecords() Log {
	l.bounds = new(l.skipped)
	l.pos = l.skipped.after
	l.skipped = numRange{after: l.pos, last: l.pos}
	return l
}

// Filter returns a view of l which shows only records with attrs matching args,
// which are matched like args of checks.
// Filters of a view of a view are combined: a record must match all of them.
//
// Use it to check strictly records of one of interleaved flows,
// e.g. of one of concurrent requests.
func (l Log) Filter(args ...any) Log {
	l.filters = append(slices.Clip(l.filters), mustNewAttrWants(args)...)
	return l
}

// Want finds the first record after l which matches msg and args, whatever its level is,
// and returns the position after it.
// If there is no such record, it reports a failure and returns l.
// [Log] describes how msg and args match.
func (l Log) Want(msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewWantQuery(nil, msg, args))
}

// WantLevel is like [Log.Want], but the record must also have exactly the level.
func (l Log) WantLevel(level slog.Level, msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewWantQuery(level, msg, args))
}

// WantDebug is like [Log.Want], but the record must also have exactly [slog.LevelDebug].
func (l Log) WantDebug(msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewWantQuery(slog.LevelDebug, msg, args))
}

// WantInfo is like [Log.Want], but the record must also have exactly [slog.LevelInfo].
func (l Log) WantInfo(msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewWantQuery(slog.LevelInfo, msg, args))
}

// WantWarn is like [Log.Want], but the record must also have exactly [slog.LevelWarn].
func (l Log) WantWarn(msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewWantQuery(slog.LevelWarn, msg, args))
}

// WantError is like [Log.Want], but the record must also have exactly [slog.LevelError].
func (l Log) WantError(msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewWantQuery(slog.LevelError, msg, args))
}

// Next checks that the next record after l matches msg and args,
// and returns the position after it.
// If it doesn't match (even if a later record matches), it reports a failure and returns l.
// [Log] describes how msg and args match.
func (l Log) Next(msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewNextQuery(nil, msg, args))
}

// NextLevel is like [Log.Next], but it ignores records below the level,
// and the next record must have exactly the level.
func (l Log) NextLevel(level slog.Level, msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewNextQuery(level, msg, args))
}

// NextDebug is like [Log.Next], but it ignores records below [slog.LevelDebug],
// and the next record must have exactly this level.
func (l Log) NextDebug(msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewNextQuery(slog.LevelDebug, msg, args))
}

// NextInfo is like [Log.Next], but it ignores records below [slog.LevelInfo],
// and the next record must have exactly this level.
func (l Log) NextInfo(msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewNextQuery(slog.LevelInfo, msg, args))
}

// NextWarn is like [Log.Next], but it ignores records below [slog.LevelWarn],
// and the next record must have exactly this level.
func (l Log) NextWarn(msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewNextQuery(slog.LevelWarn, msg, args))
}

// NextError is like [Log.Next], but it ignores records below [slog.LevelError],
// and the next record must have exactly this level.
func (l Log) NextError(msg string, args ...any) Log {
	l.t.Helper()
	return l.want(mustNewNextQuery(slog.LevelError, msg, args))
}

// NoRecords checks that there are no records after l, and returns l.
func (l Log) NoRecords() Log {
	l.t.Helper()
	return l.no(newNoQuery(nil))
}

// NoLevel checks that there are no records after l at the level and above, and returns l.
func (l Log) NoLevel(level slog.Level) Log {
	l.t.Helper()
	return l.no(newNoQuery(level))
}

// NoDebug checks that there are no records after l at [slog.LevelDebug] and above, and returns l.
func (l Log) NoDebug() Log {
	l.t.Helper()
	return l.no(newNoQuery(slog.LevelDebug))
}

// NoInfo checks that there are no records after l at [slog.LevelInfo] and above, and returns l.
func (l Log) NoInfo() Log {
	l.t.Helper()
	return l.no(newNoQuery(slog.LevelInfo))
}

// NoWarn checks that there are no records after l at [slog.LevelWarn] and above, and returns l.
func (l Log) NoWarn() Log {
	l.t.Helper()
	return l.no(newNoQuery(slog.LevelWarn))
}

// NoError checks that there are no records after l at [slog.LevelError] and above, and returns l.
func (l Log) NoError() Log {
	l.t.Helper()
	return l.no(newNoQuery(slog.LevelError))
}

// Has reports whether there is a record after l which matches msg and args,
// whatever its level is.
// Unlike [Log.Want], it never reports a failure.
func (l Log) Has(msg string, args ...any) bool {
	return l.has(mustNewWantQuery(nil, msg, args))
}

// HasLevel is like [Log.Has], but the record must also have exactly the level.
func (l Log) HasLevel(level slog.Level, msg string, args ...any) bool {
	return l.has(mustNewWantQuery(level, msg, args))
}

// HasDebug is like [Log.Has], but the record must also have exactly [slog.LevelDebug].
func (l Log) HasDebug(msg string, args ...any) bool {
	return l.has(mustNewWantQuery(slog.LevelDebug, msg, args))
}

// HasInfo is like [Log.Has], but the record must also have exactly [slog.LevelInfo].
func (l Log) HasInfo(msg string, args ...any) bool {
	return l.has(mustNewWantQuery(slog.LevelInfo, msg, args))
}

// HasWarn is like [Log.Has], but the record must also have exactly [slog.LevelWarn].
func (l Log) HasWarn(msg string, args ...any) bool {
	return l.has(mustNewWantQuery(slog.LevelWarn, msg, args))
}

// HasError is like [Log.Has], but the record must also have exactly [slog.LevelError].
func (l Log) HasError(msg string, args ...any) bool {
	return l.has(mustNewWantQuery(slog.LevelError, msg, args))
}

// IsNext reports whether the next record after l matches msg and args.
// Unlike [Log.Next], it never reports a failure.
func (l Log) IsNext(msg string, args ...any) bool {
	return l.has(mustNewNextQuery(nil, msg, args))
}

// IsNextLevel is like [Log.IsNext], but it ignores records below the level,
// and the next record must have exactly the level.
func (l Log) IsNextLevel(level slog.Level, msg string, args ...any) bool {
	return l.has(mustNewNextQuery(level, msg, args))
}

// IsNextDebug is like [Log.IsNext], but it ignores records below [slog.LevelDebug],
// and the next record must have exactly this level.
func (l Log) IsNextDebug(msg string, args ...any) bool {
	return l.has(mustNewNextQuery(slog.LevelDebug, msg, args))
}

// IsNextInfo is like [Log.IsNext], but it ignores records below [slog.LevelInfo],
// and the next record must have exactly this level.
func (l Log) IsNextInfo(msg string, args ...any) bool {
	return l.has(mustNewNextQuery(slog.LevelInfo, msg, args))
}

// IsNextWarn is like [Log.IsNext], but it ignores records below [slog.LevelWarn],
// and the next record must have exactly this level.
func (l Log) IsNextWarn(msg string, args ...any) bool {
	return l.has(mustNewNextQuery(slog.LevelWarn, msg, args))
}

// IsNextError is like [Log.IsNext], but it ignores records below [slog.LevelError],
// and the next record must have exactly this level.
func (l Log) IsNextError(msg string, args ...any) bool {
	return l.has(mustNewNextQuery(slog.LevelError, msg, args))
}

// want runs a search by Want* or Next*, reports its result
// and returns l positioned after the found record.
func (l Log) want(q query) Log {
	l.t.Helper()

	entries := l.visible()
	found, reason := q.Search(entries)
	l.report(found != nil, q, entries, reason)

	if found == nil {
		l.skipped = numRange{after: l.pos, last: l.pos}
		return l
	}
	l.skipped = numRange{after: l.pos, last: found.Num - 1}
	l.pos = found.Num
	return l
}

// no runs a check by No*.
func (l Log) no(q query) Log {
	l.t.Helper()
	entries := l.visible()
	unwanted, reason := q.Search(entries)
	l.report(unwanted == nil, q, entries, reason)
	return l
}

// has runs a check by Has* or IsNext*.
func (l Log) has(q query) bool {
	entries := l.visible()
	found, _ := q.Search(entries)
	return found != nil
}

// visible returns records logged so far which checks of l see.
func (l Log) visible() []entry {
	entries := l.rec.Snapshot()
	if l.bounds != nil {
		entries = entries[:l.bounds.last]
	}
	entries = entries[l.pos:]

	// The most common case: without a copy a check of 1000 records is 2-9 times faster,
	// see BenchmarkLog_Has.
	if len(l.filters) == 0 {
		return entries
	}
	var visible []entry
	for _, e := range entries {
		ok, _ := l.filters.Match(e)
		if ok {
			visible = append(visible, e)
		}
	}
	return visible
}

// numRange is a range of records with after < entry.Num <= last.
type numRange struct{ after, last int }

// String returns the range as messages show it.
func (r numRange) String() string {
	if r.after == r.last {
		return "no records"
	}
	return fmt.Sprintf("records %d..%d", r.after+1, r.last)
}
