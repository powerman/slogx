package slogtest

import (
	"log/slog"
	"reflect"
	"strconv"
	"strings"
	"unicode"
)

// attrValue is a value of an attr as checks see it, taken when the record is logged.
type attrValue struct {
	text string
	err  error
	kind slog.Kind
	typ  reflect.Type // Go type for [slog.KindAny] (nil for a nil value), nil for other kinds.
}

// newAttrValue returns v as checks see it.
// The v must be resolved.
func newAttrValue(v slog.Value) attrValue {
	av := attrValue{
		text: v.String(),
		kind: v.Kind(),
	}
	av.err, _ = v.Any().(error)
	if av.kind == slog.KindAny {
		av.typ = reflect.TypeOf(v.Any())
	}
	return av
}

// Text returns [slog.Value.String] of the value.
func (v attrValue) Text() string { return v.text }

// Err returns the value if it is an error (maybe a typed nil pointer), otherwise nil.
// A nil error is not an error here: a logged nil has no type, whatever variable it was in.
func (v attrValue) Err() error { return v.err }

// String returns the text of the value as messages show it:
// quoted like [slog.TextHandler] does, only if needed.
func (v attrValue) String() string {
	needsQuoting := v.text == "" || strings.ContainsFunc(v.text, func(r rune) bool {
		return r == '=' ||
			r == '"' ||
			r == unicode.ReplacementChar ||
			unicode.IsSpace(r) ||
			!unicode.IsPrint(r)
	})
	if needsQuoting {
		return strconv.Quote(v.text)
	}
	return v.text
}

// SameType reports whether v and other have the same [slog.Kind],
// and the same Go type for [slog.KindAny].
func (v attrValue) SameType(other attrValue) bool {
	return v.kind == other.kind && v.typ == other.typ
}

// TypeName returns the type of the value as messages show it:
// the Go type for [slog.KindAny], otherwise the kind.
func (v attrValue) TypeName() string {
	if v.kind != slog.KindAny {
		return v.kind.String()
	}
	if v.typ == nil {
		return "<nil>"
	}
	return v.typ.String()
}

// attrValues has the value of each attr by its dotted key, the last one if there are several.
type attrValues map[string]attrValue

// Add adds the value of a printed attr, or values of attrs of its group.
func (vs attrValues) Add(a slog.Attr) {
	walkValues(nil, a, func(key string, v slog.Value) {
		vs[key] = newAttrValue(v)
	})
}
