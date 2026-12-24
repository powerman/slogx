package slogtest

import (
	"fmt"
	"log/slog"
	"strings"
)

// attrWants are wants of values of attrs.
type attrWants []attrWant

// mustNewAttrWants returns wants from args: pairs of a dotted key and a want.
// It panics on a bug of the test:
// an odd count, a non-string key, an invalid regexp or an empty group.
func mustNewAttrWants(args []any) attrWants {
	if len(args)%2 != 0 {
		panic(fmt.Sprintf("slogtest: odd number of args: %d", len(args)))
	}
	var wants attrWants
	for i := 0; i < len(args); i += 2 {
		key, ok := args[i].(string)
		if !ok {
			panic(fmt.Sprintf("slogtest: key %v (%T) isn't a string", args[i], args[i]))
		}
		wants = append(wants, wantsOfAttr(key, args[i+1])...)
	}
	return wants
}

// wantsOfAttr returns the want of the attr with the key,
// or wants of each attr in the group if want is a group.
func wantsOfAttr(key string, want any) attrWants {
	if pat, ok := want.(string); ok {
		return attrWants{{Key: key, Want: mustNewPatternWant(pat)}}
	}
	var wants attrWants
	walkValues(nil, slog.Any(key, want), func(key string, v slog.Value) {
		wants = append(wants, attrWant{Key: key, Want: newValueWant(v)})
	})
	if len(wants) == 0 { // It would match any record.
		panic(fmt.Sprintf("slogtest: want of %q is an empty group", key))
	}
	return wants
}

// String returns the wants as messages show a view: "key=want key2=want2".
func (ws attrWants) String() string {
	parts := make([]string, len(ws))
	for i, w := range ws {
		parts[i] = w.Key + "=" + w.Want.String()
	}
	return strings.Join(parts, " ")
}

// Match reports whether e matches all wants, and why for each want it doesn't match.
func (ws attrWants) Match(e entry) (ok bool, mismatches []string) {
	for _, w := range ws {
		matched, mismatch := w.match(e)
		if !matched {
			mismatches = append(mismatches, mismatch)
		}
	}
	return len(mismatches) == 0, mismatches
}

// attrWant is a want of the value of an attr.
type attrWant struct {
	Key  string // Dotted.
	Want valueWant
}

// match reports whether e matches w, and why if it doesn't.
func (w attrWant) match(e entry) (ok bool, mismatch string) {
	got, ok := e.Attrs[w.Key]
	if !ok {
		return false, "no attr " + w.Key
	}
	ok, mismatch = w.Want.Match(got)
	if !ok {
		return false, "attr " + w.Key + "=" + mismatch
	}
	return true, ""
}
