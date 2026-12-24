package slogtest_test

import (
	"fmt"
	"log/slog"
	"testing"

	"github.com/powerman/check"
)

type user struct {
	id   int
	name string
	err  error
}

func (u user) LogValue() slog.Value {
	var optional slog.Attr
	if u.name != "" {
		optional = slog.String("name", u.name)
	}
	return slog.GroupValue(slog.Int("id", u.id), optional,
		slog.Any("last", slog.GroupValue(slog.Any("err", u.err))))
}

// A want of a group is a want of each attr in it.
func TestLog_Want_group(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	logger, log, f := newLog()
	bob := user{id: 1, name: "b+b", err: fmt.Errorf("x: %w", errA)}
	logger.Info("msg", "u", bob, slog.Group("g", "a", 1, "b", "x y"), "k", 5)

	log.Want("msg", "u", bob)
	log.Want("msg", "u", user{id: 1, err: errA}) // Attrs missing in the want are ignored.
	log.Want("msg", "g", slog.GroupValue(slog.Int("a", 1)))
	log.Want("msg", "g", slog.GroupValue(slog.Group("", slog.Int("a", 1)), slog.String("b", "x y")))
	log.Want("msg", "", slog.GroupValue(slog.Any("u", bob), slog.Int("k", 5)))
	log.Filter("u", bob).Want("msg")
	t.Len(f.Take(), 0)

	log.Want("msg", "u", user{id: 2, name: "b+b", err: errA})
	t.Match(f.Take()[0], `attr u\.id=1, want 2\n`)
	log.Want("msg", "u", user{id: 1, name: "b", err: errA}) // A string in a group is exact.
	t.Match(f.Take()[0], `attr u\.name=b\+b, want b\n`)
	log.Want("msg", "u", user{id: 1, err: errB})
	t.Match(f.Take()[0], `attr u\.last\.err="x: a", want errors\.Is b\n`)
	log.Want("msg", "k", slog.GroupValue(slog.Int("a", 1)))
	t.Match(f.Take()[0], `no attr k\.a\n`)
	log.Want("msg", "u", ".*") // There is no value of the group itself.
	t.Match(f.Take()[0], `no attr u\n`)
}

func TestLog_Want_panics(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	_, log, _ := newLog()
	//nolint:staticcheck // Tests of panics on a bug of the test.
	t.PanicMatch(func() { log.Want("msg", "k") }, `^slogtest: odd number of args: 1$`)
	t.PanicMatch(func() { log.Want("msg", 1, 2) }, `^slogtest: key 1 \(int\) isn't a string$`)
	t.PanicMatch(func() { log.Want("msg", "g", slog.GroupValue()) }, `^slogtest: want of "g" is an empty group$`)
	t.PanicMatch(func() { log.Want("(") }, "missing closing \\): `\\(`$")
	t.PanicMatch(func() { log.Want(")|(") }, "unexpected \\): `\\)\\|\\(`$")
	t.PanicMatch(func() { log.Want("msg", "k", "(") }, `missing closing \)`)
	t.PanicMatch(func() { log.Filter("k") }, `odd number of args`) //nolint:staticcheck // Same.
	t.PanicMatch(func() { log.Has("msg", "k", "(") }, `missing closing \)`)
}
