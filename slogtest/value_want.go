package slogtest

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

// valueWant is a want of a value.
type valueWant interface {
	// Match reports whether got matches the want.
	// If it doesn't, mismatch is got and the want as messages show them.
	Match(got attrValue) (ok bool, mismatch string)
	// String returns the want as messages show it.
	String() string
}

// newValueWant returns a want of v itself, even if it is a string.
// The v must be resolved.
func newValueWant(v slog.Value) valueWant {
	want := newAttrValue(v)
	// A nil error needs exactWant:
	// errors.Is(got.Err(), nil) is true for any got which is not an error.
	if want.Err() != nil {
		return errorWant{want}
	}
	return exactWant{want}
}

// errorWant matches an error by [errors.Is].
type errorWant struct{ attrValue }

func (w errorWant) Match(got attrValue) (ok bool, mismatch string) {
	if got.Err() == nil {
		return false, typeMismatch(got, w.attrValue)
	}
	if !errors.Is(got.Err(), w.Err()) {
		mismatch = fmt.Sprintf("%s, want errors.Is %s", got, w)
		similar := strings.Contains(got.Text(), w.Text()) || strings.Contains(w.Text(), got.Text())
		if similar { // The texts do not explain the mismatch.
			mismatch += " (different instances?)"
		}
		return false, mismatch
	}
	return true, ""
}

// exactWant matches a value of the same type with the same text.
type exactWant struct{ attrValue }

func (w exactWant) Match(got attrValue) (ok bool, mismatch string) {
	if !got.SameType(w.attrValue) {
		return false, typeMismatch(got, w.attrValue)
	}
	if got.Text() != w.Text() {
		return false, fmt.Sprintf("%s, want %s", got, w)
	}
	return true, ""
}

// patternWant matches a value of any type by its text.
type patternWant struct{ pattern }

// mustNewPatternWant returns a want of a value whose text matches the pat.
func mustNewPatternWant(pat string) patternWant {
	return patternWant{mustNewPattern(pat)}
}

func (w patternWant) Match(got attrValue) (ok bool, mismatch string) {
	if !w.pattern.Match(got.Text()) {
		return false, fmt.Sprintf("%s, want %s", got, w)
	}
	return true, ""
}

// typeMismatch returns got and want, which have different types, as messages show them.
func typeMismatch(got, want attrValue) string {
	return fmt.Sprintf("%s (%s), want %s (%s)", got, got.TypeName(), want, want.TypeName())
}
