package slogx

import (
	"cmp"
	"context"
	"debug/gosym"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
)

// PackageKey is the key of the caller's package added by [NewAddPackageHandler].
const PackageKey = "pkg"

// AddPackageHandlerConfig maps the caller's full package path to a log value.
// All fields are optional and apply once each, in the order shown.
// Prefixes match literally, with the longest match winning at each step.
type AddPackageHandlerConfig struct {
	// GroupPrefixes replaces the entire path when it starts with a matching prefix.
	GroupPrefixes map[string]string
	// StripPrefixes removes a matching prefix from the resulting name.
	StripPrefixes []string
	// Rename replaces an exact match of the resulting name.
	Rename map[string]string
}

// Resolve returns a deep copy of cfg with strip prefixes ordered longest first.
// It is idempotent. All configurations are valid.
func (cfg AddPackageHandlerConfig) Resolve() (AddPackageHandlerConfig, error) {
	cfg.GroupPrefixes = maps.Clone(cfg.GroupPrefixes)
	cfg.StripPrefixes = slices.Clone(cfg.StripPrefixes)
	slices.SortFunc(cfg.StripPrefixes, longerPrefixFirst)
	cfg.Rename = maps.Clone(cfg.Rename)
	return cfg, nil
}

func longerPrefixFirst(a, b string) int {
	return cmp.Or(cmp.Compare(len(b), len(a)), strings.Compare(a, b))
}

// NewAddPackageHandler adds the caller's package as a top-level [PackageKey]
// attribute, even when the logger uses [slog.Logger.WithGroup].
// It omits the attribute if the record has no known caller or the mapped name is empty.
// The handler caches the mapped name per call site.
func NewAddPackageHandler(next slog.Handler, cfg AddPackageHandlerConfig) *WrapHandler {
	return NewWrapHandler(next, newAddPackageConfig(cfg))
}

// NewAddPackageMiddleware turns [NewAddPackageHandler] into a [Middleware].
func NewAddPackageMiddleware(cfg AddPackageHandlerConfig) Middleware {
	return NewWrapMiddleware(newAddPackageConfig(cfg))
}

func newAddPackageConfig(cfg AddPackageHandlerConfig) WrapHandlerConfig {
	cfg, _ = cfg.Resolve()
	names := packageNames{
		cfg:      cfg,
		prefixes: slices.SortedFunc(maps.Keys(cfg.GroupPrefixes), longerPrefixFirst),
	}
	return WrapHandlerConfig{
		ProxyWithAttrs: true,
		Handle: func(ctx context.Context, r slog.Record, goa *GroupOrAttrs, next slog.Handler) error {
			r = goa.Record(r)
			if name := names.lookup(&r); name != "" {
				r = r.Clone()
				r.AddAttrs(slog.String(PackageKey, name))
			}
			return next.Handle(ctx, r)
		},
	}
}

type packageNames struct {
	cfg      AddPackageHandlerConfig
	prefixes []string
	cache    sync.Map // [uintptr]string
}

func (names *packageNames) lookup(r *slog.Record) string {
	if cached, ok := names.cache.Load(r.PC); ok {
		return cached.(string)
	}
	// Record.PC is a return address. Source resolves inlined callers correctly.
	source := r.Source()
	if source == nil || source.Function == "" {
		return ""
	}
	sym := gosym.Sym{Name: source.Function}
	name := names.mapName(sym.PackageName())
	names.cache.Store(r.PC, name)
	return name
}

func (names *packageNames) mapName(name string) string {
	for _, prefix := range names.prefixes {
		if strings.HasPrefix(name, prefix) {
			name = names.cfg.GroupPrefixes[prefix]
			break
		}
	}
	for _, prefix := range names.cfg.StripPrefixes {
		if rest, ok := strings.CutPrefix(name, prefix); ok {
			name = rest
			break
		}
	}
	if replacement, ok := names.cfg.Rename[name]; ok {
		return replacement
	}
	return name
}
