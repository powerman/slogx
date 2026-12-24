package slogtest_test

import (
	"fmt"
	"testing"
	"time"
)

// A string want is a regexp which matches a part of the text bounded by whitespace or edges,
// except an empty string, which matches only an empty value.
func TestLog_Want_stringBounds(tt *testing.T) {
	tt.Parallel()

	const errText = "open /x: no such file or directory"
	tests := []struct {
		got   any
		want  string
		match bool
	}{
		{1, "1", true},
		{10, "1", false},
		{21, "1", false},
		{1.5, "1", false},
		{time.Second, "1", false},
		{"a b c", "b", true},
		{"a b c", "a b", true},
		{"a b c", "^a b c$", true},
		{"a b c", "^b", false},
		{"ab", "^a", false},
		{"ab", "^a.*", true},
		{errText, "no such file", true},
		{errText, "open /x", false},
		{errText, "open /x:", true},
		{"a+b", "a+b", false},
		{"not ok", "ok", true},
		{"not ok", "^ok$", false},
		{"", "", true},
		{"", "^$", true},
		{"x", "", false},
		{"a  b", "", false},
		{"", ".*", true},
		{"x", ".*", true},
	}
	for _, tc := range tests {
		tt.Run(fmt.Sprintf("%v~%s", tc.got, tc.want), func(tt *testing.T) {
			tt.Parallel()
			testWantAttr(tt, tc.got, tc.want, tc.match)
		})
	}
}
