/*
Package slogx contains extensions for [log/slog].

# Handlers

  - [LayoutHandler] is an alternative to [slog.TextHandler]
    with configurable key formatting and ordering,
    designed for compact and easy to read output.
    It is a drop-in replacement for [slog.TextHandler] unless key ordering is configured.
    See [LayoutHandlerOptions] for details and examples.
  - [NewContextHandler] creates a handler that delegates to another handler stored in a context.
    This allows to add attributes and groups into context
    using [ContextWith], [ContextWithAttrs], and [ContextWithGroup] functions
    and have them automatically included in log records
    when using default logger functions like [slog.InfoContext] etc.
    [HandlerFromContext] returns the handler stored in a context.
    [NewDefaultContextLogger] provides a compatibility with third-party libraries
    which use non-Context-aware slog functions/methods.
    [NewContextMiddleware] provides a compatibility with [github.com/samber/slog-multi.Pipe].
  - [NewAddPackageHandler] adds the caller's package as a top-level [PackageKey] attribute.
    See [AddPackageHandlerConfig] for grouping and shortening package paths.
    [NewAddPackageMiddleware] supports [github.com/samber/slog-multi.Pipe].
  - [NewBootstrapHandler] holds records during the bootstrap of a process,
    until the application knows what, how and where to log (e.g. flags are parsed),
    then replays them through the real handler and becomes a pass-through to it.
    See [BootstrapHandlerConfig] for details.
  - [WrapHandler] is a building block for handlers that want to wrap another handler.
    See [WrapHandlerConfig] for details.
    [NewWrapMiddleware] provides a compatibility with [github.com/samber/slog-multi.Pipe].

# Helpers

  - [ChainReplaceAttr] allows to run multiple functions using [slog.HandlerOptions].ReplaceAttr.
  - [LevelWord] is a ReplaceAttr function which outputs levels as lowercase words.
  - [Stack] is a pre-defined attribute that resolves to a stack trace formatted as panic output.
  - [NewError] and [NewErrorAttrs] attach slog attributes to an error, to log them later
    (when the error is logged) using ReplaceAttr function returned by [ErrorAttrs].
    Use [ErrorStack] to add a stack trace to the error attributes.
  - [LogSkip] and [LogAttrsSkip] are building blocks for your own logging helpers,
    allowing to skip stack frames when reporting the caller by [slog.HandlerOptions].AddSource.
    Use [StackSkip] to add a stack trace in such helpers.

# Testing

  - [github.com/powerman/slogx/slogtest] checks what the code under test logs:
    the message, the level and the attrs of calls of slog, instead of the printed text.
*/
package slogx
