package slogx_test

import (
	"bytes"
	"log/slog"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/powerman/check"
	slogmulti "github.com/samber/slog-multi"

	"github.com/powerman/slogx"
)

const callerPackage = "github.com/powerman/slogx_test"

func TestAddPackageHandlerConfig_Resolve(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	cfg := slogx.AddPackageHandlerConfig{
		GroupPrefixes: map[string]string{"github.com/": "github"},
		StripPrefixes: []string{"github.com/", "github.com/powerman/"},
		Rename:        map[string]string{"github": "gh"},
	}
	resolved, err := cfg.Resolve()
	t.Nil(err)
	t.DeepEqual(resolved.StripPrefixes, []string{"github.com/powerman/", "github.com/"})
	t.Equal(cfg.StripPrefixes[0], "github.com/")
	again, err := resolved.Resolve()
	t.Nil(err)
	t.DeepEqual(again, resolved)

	cfg.GroupPrefixes["github.com/"] = "changed"
	cfg.StripPrefixes[1] = "changed"
	cfg.Rename["github"] = "changed"
	t.DeepEqual(again, resolved)
	t.Equal(resolved.GroupPrefixes["github.com/"], "github")
	t.Equal(resolved.StripPrefixes[0], "github.com/powerman/")
	t.Equal(resolved.Rename["github"], "gh")
}

func TestAddPackageHandler(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	var buf bytes.Buffer
	handler := slogx.NewAddPackageHandler(newTextHandler(&buf, nil), slogx.AddPackageHandlerConfig{})
	log := slog.New(handler).With("app", "demo").WithGroup("req").With("id", 1)
	log.Debug("hidden")
	log.Info("message", "ok", true)
	t.Equal(buf.String(), "level=INFO msg=message app=demo req.id=1 req.ok=true pkg="+callerPackage+"\n")

	buf.Reset()
	r := slog.NewRecord(time.Time{}, slog.LevelInfo, "no source", 0)
	t.Nil(handler.Handle(t.Context(), r))
	t.Equal(buf.String(), "level=INFO msg=\"no source\"\n")
}

func TestAddPackageMiddleware(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	cfg := slogx.AddPackageHandlerConfig{
		GroupPrefixes: map[string]string{"github.com/": "other", "github.com/powerman/": "org/libs/log"},
		StripPrefixes: []string{"org/", "org/libs/"},
		Rename:        map[string]string{"log": "logger"},
	}
	middleware := slogx.NewAddPackageMiddleware(cfg)
	clear(cfg.GroupPrefixes)
	clear(cfg.StripPrefixes)
	clear(cfg.Rename)
	var buf bytes.Buffer
	log := slog.New(slogmulti.Pipe(middleware).Handler(newTextHandler(&buf, nil)))
	log.WithGroup("req").Info("message", "id", 1)
	t.Equal(buf.String(), "level=INFO msg=message req.id=1 pkg=logger\n")
}

func TestAddPackageHandlerConcurrent(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	var buf bytes.Buffer
	next := newTextHandler(&buf, nil)
	first := slogx.NewAddPackageHandler(next, slogx.AddPackageHandlerConfig{
		StripPrefixes: []string{"github.com/", "github.com/powerman/"},
	})
	second := slogx.NewAddPackageHandler(next, slogx.AddPackageHandlerConfig{
		Rename: map[string]string{callerPackage: "local"},
	})
	var pcs [1]uintptr
	runtime.Callers(1, pcs[:])
	r := slog.NewRecord(time.Time{}, slog.LevelInfo, "test", pcs[0])
	// Back the copied records with a shared slice of attributes.
	for i := range 8 {
		r.AddAttrs(slog.Int("value", i))
	}
	var wg sync.WaitGroup
	for _, handler := range []*slogx.WrapHandler{first, second, first, second} {
		wg.Go(func() {
			err := handler.Handle(tt.Context(), r)
			if err != nil {
				tt.Error(err)
			}
		})
	}
	wg.Wait()
	t.Equal(r.NumAttrs(), 8)
	t.Equal(bytes.Count(buf.Bytes(), []byte(" pkg=slogx_test\n")), 2)
	t.Equal(bytes.Count(buf.Bytes(), []byte(" pkg=local\n")), 2)
}
