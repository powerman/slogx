package slogtest

import (
	"fmt"
	"strings"
)

// Messages of checks look like this:
//
//	NextWarn("retry", "n", 3): next record 4 "retry": level ERROR, want WARN; attr n=2, want 3
//	view: records 2..5, filter req_id=1
//	records after 3:
//		4: level=ERROR msg=retry req_id=1 n=2
//		5: level=INFO msg=done req_id=1
//
// The first line is the check as the test calls it, and the reason of its result.
// The view is shown only if it isn't default: its bounds ("no records" if they are empty),
// its filter or both.
// Then go all records which the check could see, or "records after 3: none".
// Records are numbered from 1 in the order of logging, and a view doesn't change their numbers.
//
// Reasons of failed checks:
//
//	Want*  no record with a matching message
//	       record 2 "retry": level INFO, want WARN; attr n=1, want 3; no attr x
//	Next*  no next record at WARN and above
//	       next record 4 "failed": level ERROR, want WARN
//	       next record 1 "started": message doesn't match
//	No*    unwanted record 3 "retry"
//
// Reasons of passed checks, which are shown when a TODO check passes:
//
//	Want*, Next*  found record 1 "started"
//	No*           no records found at WARN and above
//
// If t has no own TODO, messages of TODO checks have a prefix before the check:
//
//	TODO check passed, remove TODO: Want("started"): found record 1 "started"
//	TODO: Want("missing"): no record with a matching message

// checker is t which reports checks itself, e.g. [github.com/powerman/check.TB].
type checker interface {
	True(cond bool, msg ...any) bool
}

// report reports the result of a check of entries by q.
// The reason explains the result, whatever ok is.
func (l Log) report(ok bool, q query, entries []entry, reason string) {
	l.t.Helper()

	msg := l.message(ok, q, entries, reason)
	passed := ok != l.invert
	t, isChecker := l.t.(checker)
	switch {
	case isChecker: // It needs msg even if passed: t may be a TODO itself.
		t.True(passed, msg)
	case !passed:
		l.t.Errorf("%s", msg)
	case l.invert:
		l.t.Logf("%s", msg)
	}
}

// message returns the message of a check:
// the check, the reason, the view (if it is not default) and the dump of visible records.
func (l Log) message(ok bool, q query, entries []entry, reason string) string {
	var b strings.Builder
	switch {
	case l.invert && ok:
		b.WriteString("TODO check passed, remove TODO: ")
	case l.invert:
		b.WriteString("TODO: ")
	}
	fmt.Fprintf(&b, "%s: %s\n", q, reason)
	view := l.view()
	if view != "" {
		fmt.Fprintf(&b, "view: %s\n", view)
	}
	l.dump(&b, entries)
	return b.String()
}

// view describes bounds and filters of l, or returns "" for the default view.
func (l Log) view() string {
	var parts []string
	if l.bounds != nil {
		parts = append(parts, l.bounds.String())
	}
	if len(l.filters) > 0 {
		parts = append(parts, "filter "+l.filters.String())
	}
	return strings.Join(parts, ", ")
}

// dump writes visible records after l.
func (l Log) dump(b *strings.Builder, entries []entry) {
	fmt.Fprintf(b, "records after %d:", l.pos)
	for _, e := range entries {
		fmt.Fprintf(b, "\n\t%d: %s", e.Num, e.Line)
	}
	if len(entries) == 0 {
		b.WriteString(" none")
	}
}
