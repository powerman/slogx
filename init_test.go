package slogx_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/powerman/check"
)

func removeTime(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && len(groups) == 0 {
		return slog.Attr{}
	}
	return a
}

func makeTextResults(t *check.TB, buf *bytes.Buffer) func() []map[string]any {
	t.Helper()
	ident := `("[^"]*"|[^"]\S*)`
	attr := fmt.Sprintf(`%s=%s`, ident, ident)
	attrRe := regexp.MustCompile(`^` + attr + `(?: |$)`)
	return func() []map[string]any {
		var ms []map[string]any
		for line := range strings.SplitSeq(buf.String(), "\n") {
			if line == "" {
				continue
			}
			m := make(map[string]any)
			for line != "" {
				match := attrRe.FindStringSubmatch(line)
				t.Must(t.Len(match, 3))
				line = line[len(match[0]):]
				for i := range 2 {
					if match[i+1][0] == '"' {
						var err error
						match[i+1], err = strconv.Unquote(match[i+1])
						t.Nil(err)
					}
				}
				keyElems := strings.Split(match[1], ".")
				key := keyElems[len(keyElems)-1]
				m2 := m
				for _, g := range keyElems[:len(keyElems)-1] {
					if _, ok := m2[g]; !ok {
						m2[g] = make(map[string]any)
					}
					m2 = m2[g].(map[string]any)
				}
				m2[key] = match[2]
			}
			ms = append(ms, m)
		}
		return ms
	}
}

// skipNilDereferenceOnPPC64LE skips a test which recovers from a nil dereference,
// because CI runs it under QEMU, which leaves garbage in the saved DAR register.
// Go uses it as the fault address, so sometimes it throws a fatal error instead of a panic.
// See https://gitlab.com/qemu-project/qemu/-/work_items/5285.
func skipNilDereferenceOnPPC64LE(tt *testing.T) {
	tt.Helper()
	if runtime.GOARCH == "ppc64le" {
		tt.Skip("nil dereference may be fatal under QEMU")
	}
}

// skipNilDereferenceOnWindows skips a test which recovers from a nil dereference,
// because on some CPUs Windows saves more data on the goroutine stack than Go reserves for it.
// This corrupts memory, so sometimes the process crashes later in an unrelated place.
// See https://go.dev/issue/81238.
func skipNilDereferenceOnWindows(tt *testing.T) {
	tt.Helper()
	if runtime.GOOS == "windows" && runtime.GOARCH == "amd64" {
		tt.Skip("nil dereference may corrupt memory on Windows")
	}
}
