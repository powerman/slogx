package slogtest

import (
	"regexp"
	"strconv"
)

// pattern matches a text by a regexp:
// a part of the text between whitespace or the edges of the text must match it.
// An empty regexp matches only an empty text.
type pattern struct {
	pat string
	re  *regexp.Regexp
}

// mustNewPattern returns a pattern for the regexp pat.
// It panics if pat is invalid.
func mustNewPattern(pat string) pattern {
	// The regexp below may be valid even if pat is not: parens of `)|(` close and open its groups.
	regexp.MustCompile(pat)

	expr := `(?:^|\s)(?:` + pat + `)(?:\s|$)`
	if pat == "" {
		expr = `^$`
	}
	return pattern{pat: pat, re: regexp.MustCompile(expr)}
}

// Pattern returns the pattern as given to mustNewPattern.
func (p pattern) Pattern() string { return p.pat }

// String returns the pattern as messages show it: Go-quoted.
func (p pattern) String() string { return strconv.Quote(p.pat) }

// Match reports whether p matches text.
func (p pattern) Match(text string) bool { return p.re.MatchString(text) }
