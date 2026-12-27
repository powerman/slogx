package slogx_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/powerman/slogx"
)

func ExampleWrapHandler_conditionalStack() {
	var buf bytes.Buffer
	sink := slog.NewTextHandler(&buf, nil)
	handler := slogx.NewWrapHandler(sink, slogx.WrapHandlerConfig{
		// Keep attributes from Logger.With visible to the callback.
		ProxyWithAttrs: false,
		Handle: func(ctx context.Context, r slog.Record, goa *slogx.GroupOrAttrs, next slog.Handler) error {
			r = goa.Record(r)
			trace := false
			hasStack := false
			r.Attrs(func(a slog.Attr) bool {
				if a.Key == "trace" && a.Value.Kind() == slog.KindBool {
					trace = a.Value.Bool()
				}
				hasStack = hasStack || a.Key == slogx.StackKey
				return true
			})
			if trace && !hasStack {
				r = r.Clone()
				r.AddAttrs(slog.Attr{Key: slogx.StackKey, Value: slogx.Stack.Value.Resolve()})
			}
			return next.Handle(ctx, r)
		},
	})
	logger := slog.New(handler)
	logger.Info("ordinary message")
	fmt.Println(strings.Contains(buf.String(), "stack="))
	buf.Reset()
	logger.With("trace", true).Info("traced message")
	fmt.Println(strings.Contains(buf.String(), "stack="))

	// Output:
	// false
	// true
}
