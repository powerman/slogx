package slogx

import (
	"context"
	"log/slog"
)

// A StackHandlerConfig configures [NewStackHandler].
type StackHandlerConfig struct {
	// MaxLevel is the highest level at which a stack is added.
	// A nil value defaults to [slog.LevelInfo].
	MaxLevel slog.Leveler
}

// Resolve returns cfg with defaults applied. It is idempotent.
func (cfg StackHandlerConfig) Resolve() (StackHandlerConfig, error) {
	if cfg.MaxLevel == nil {
		cfg.MaxLevel = slog.LevelInfo
	}
	return cfg, nil
}

// NewStackHandler adds a top-level [StackKey] attribute to enabled records whose
// level is at or below cfg.MaxLevel. The stack points to the logging call site.
// If the record already contains a StackKey attribute, including in a group, it
// is kept. Attributes attached with With before the first WithGroup call are
// passed directly to next and do not participate in this check.
//
// See the [WrapHandler] example for conditions based on attributes or source.
func NewStackHandler(next slog.Handler, cfg StackHandlerConfig) *WrapHandler {
	cfg, _ = cfg.Resolve() // The signature has no error to return.
	return NewWrapHandler(next, WrapHandlerConfig{
		ProxyWithAttrs: true,
		Handle: func(ctx context.Context, r slog.Record, goa *GroupOrAttrs, next slog.Handler) error {
			r = goa.Record(r)
			if r.Level <= cfg.MaxLevel.Level() && !recordHasStack(r) {
				// Capture now, while the logging call is still on the stack.
				r = r.Clone()
				r.AddAttrs(slog.Attr{Key: StackKey, Value: Stack.Value.Resolve()})
			}
			return next.Handle(ctx, r)
		},
	})
}

// NewStackMiddleware turns [NewStackHandler] into a [Middleware].
func NewStackMiddleware(cfg StackHandlerConfig) Middleware {
	return func(next slog.Handler) slog.Handler {
		return NewStackHandler(next, cfg)
	}
}

func recordHasStack(r slog.Record) bool {
	found := false
	r.Attrs(func(a slog.Attr) bool {
		found = isStackAttr(a)
		return !found
	})
	return found
}

func isStackAttr(a slog.Attr) bool {
	if a.Key == StackKey {
		return true
	}
	if a.Value.Kind() == slog.KindGroup {
		for _, child := range a.Value.Group() {
			if isStackAttr(child) {
				return true
			}
		}
	}
	return false
}
