package slogtest

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

type queryKind int

const (
	kindWant queryKind = iota // Want*, Has*.
	kindNext                  // Next*, IsNext*.
	kindNo                    // No*.
)

// query is a check of a record by a method of [Log]: its level, message and attrs.
type query struct {
	kind   queryKind
	method string       // The name of the method of Log, as messages show it.
	level  slog.Leveler // Nil for any level.
	msg    pattern      // An empty one matches any message. Not used by kindNo.
	attrs  attrWants    // Not used by kindNo.
}

// mustNewWantQuery returns a query of Want* and Has*, called directly by such a method.
func mustNewWantQuery(level slog.Leveler, msg string, args []any) query {
	return query{
		kind:   kindWant,
		method: callerName(1),
		level:  level,
		msg:    mustNewPattern(msg),
		attrs:  mustNewAttrWants(args),
	}
}

// mustNewNextQuery returns a query of Next* and IsNext*, called directly by such a method.
func mustNewNextQuery(level slog.Leveler, msg string, args []any) query {
	return query{
		kind:   kindNext,
		method: callerName(1),
		level:  level,
		msg:    mustNewPattern(msg),
		attrs:  mustNewAttrWants(args),
	}
}

// newNoQuery returns a query of No*, called directly by such a method.
func newNoQuery(level slog.Leveler) query {
	return query{
		kind:   kindNo,
		method: callerName(1),
		level:  level,
	}
}

// String returns the query as a call of its method.
func (q query) String() string {
	var args []string
	if strings.HasSuffix(q.method, "Level") { // Other methods have the level in the name.
		args = append(args, q.level.Level().String())
	}
	if q.kind != kindNo {
		args = append(args, q.msg.String())
	}
	for _, w := range q.attrs {
		args = append(args, strconv.Quote(w.Key), w.Want.String())
	}
	return q.method + "(" + strings.Join(args, ", ") + ")"
}

// Search returns the record found by q, or nil, and the reason of this result.
// For kindNo a found record is a failure of the check, for other kinds it's a success.
func (q query) Search(entries []entry) (found *entry, reason string) {
	switch q.kind {
	case kindNext:
		return q.next(entries)
	case kindNo:
		return q.unwanted(entries)
	default:
		return q.find(entries)
	}
}

// find returns the first record which matches q, or nil, and the reason of this result.
// A failure is explained by the first record with a matching message.
func (q query) find(entries []entry) (found *entry, reason string) {
	for i, e := range entries {
		ok, mismatch := q.match(e)
		if ok {
			return &entries[i], "found " + e.Ref()
		}
		if reason == "" && q.matchMsg(e) {
			reason = e.Ref() + ": " + mismatch
		}
	}
	if reason == "" {
		reason = "no record with a matching message"
	}
	return nil, reason
}

// next returns the first record at the threshold of q if it matches q, or nil,
// and the reason of this result.
func (q query) next(entries []entry) (found *entry, reason string) {
	for i, e := range entries {
		if !q.seesLevel(e) {
			continue
		}
		ok, mismatch := q.match(e)
		if ok {
			return &entries[i], "found " + e.Ref()
		}
		return nil, "next " + e.Ref() + ": " + mismatch
	}
	return nil, q.withThreshold("no next record")
}

// unwanted returns the first record at the threshold of q, or nil,
// and the reason of this result.
func (q query) unwanted(entries []entry) (found *entry, reason string) {
	for i, e := range entries {
		if q.seesLevel(e) {
			return &entries[i], "unwanted " + e.Ref()
		}
	}
	return nil, q.withThreshold("no records found")
}

// match reports whether e matches q, and why if it doesn't.
func (q query) match(e entry) (ok bool, mismatch string) {
	var mismatches []string
	if !q.matchMsg(e) {
		mismatches = append(mismatches, "message doesn't match")
	}
	if q.level != nil && e.Level != q.level.Level() {
		mismatches = append(mismatches, fmt.Sprintf("level %s, want %s", e.Level, q.level.Level()))
	}
	_, attrMismatches := q.attrs.Match(e)
	mismatches = append(mismatches, attrMismatches...)
	return len(mismatches) == 0, strings.Join(mismatches, "; ")
}

// matchMsg reports whether the message of e matches q.
func (q query) matchMsg(e entry) bool {
	return q.msg.Pattern() == "" || q.msg.Match(e.Msg)
}

// seesLevel reports whether the level of e is at the threshold of q or above.
func (q query) seesLevel(e entry) bool {
	return q.level == nil || e.Level >= q.level.Level()
}

// withThreshold returns text about records with the threshold of q added, if q has it.
func (q query) withThreshold(text string) string {
	if q.level == nil {
		return text
	}
	return text + " at " + q.level.Level().String() + " and above"
}
