package slogx_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/powerman/check"
	"go.uber.org/mock/gomock"

	"github.com/powerman/slogx"
)

func TestLogSkip(tt *testing.T) {
	tt.Parallel()
	skipNilDereferenceOnPPC64LE(tt)
	skipNilDereferenceOnWindows(tt)
	t := check.Must(tt)

	var buf bytes.Buffer
	ctx := t.Context()
	h := slog.NewTextHandler(&buf, &slog.HandlerOptions{AddSource: true, Level: slog.LevelError})

	slogx.LogSkip(ctx, 0, h, slog.LevelWarn, "message", "err", io.EOF)
	t.Len(buf.String(), 0)

	t.Panic(func() { slogx.LogSkip(ctx, 0, nil, slog.LevelError, "message", "err", io.EOF) })

	slogx.LogSkip(ctx, 0, h, slog.LevelError, "message", "err", io.EOF)
	t.Match(buf.String(), "level=ERROR source=\\S*/skip_test.go:31 msg=message err=EOF")

	buf.Reset()
	func() {
		slogx.LogSkip(ctx, 1, h, slog.LevelError, "message", "err", io.EOF)
	}()
	t.Match(buf.String(), "level=ERROR source=\\S*/skip_test.go:37 msg=message err=EOF")
}

func TestLogAttrsSkip(tt *testing.T) {
	tt.Parallel()
	skipNilDereferenceOnPPC64LE(tt)
	skipNilDereferenceOnWindows(tt)
	t := check.Must(tt)

	var buf bytes.Buffer
	ctx := t.Context()
	h := slog.NewTextHandler(&buf, &slog.HandlerOptions{AddSource: true, Level: slog.LevelWarn})

	slogx.LogAttrsSkip(ctx, 0, h, slog.LevelInfo, "message", slog.Attr{Key: "ID", Value: slog.IntValue(18)})
	t.Len(buf.String(), 0)

	t.Panic(func() {
		slogx.LogAttrsSkip(ctx, 0, nil, slog.LevelWarn, "message", slog.Attr{Key: "ID", Value: slog.IntValue(18)})
	})

	slogx.LogAttrsSkip(ctx, 0, h, slog.LevelWarn, "message", slog.Attr{Key: "ID", Value: slog.IntValue(18)})
	t.Match(buf.String(), "level=WARN source=\\S*/skip_test.go:58 msg=message ID=18")

	buf.Reset()
	func() {
		slogx.LogAttrsSkip(ctx, 1, h, slog.LevelWarn, "message", slog.Attr{Key: "ID", Value: slog.IntValue(18)})
	}()
	t.Match(buf.String(), "level=WARN source=\\S*/skip_test.go:64 msg=message ID=18")
}

func TestLogSkipCtx(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	ctrl := gomock.NewController(t)

	h := NewMockHandler(ctrl)
	ctx := context.Background() //nolint:usetesting // LogSkip nil ctx → context.Background().
	h.EXPECT().Enabled(ctx, slog.LevelError).Return(true)
	h.EXPECT().Handle(ctx, gomock.Any()).Return(nil)
	slogx.LogSkip(nil, 0, h, slog.LevelError, "message", "err", io.EOF) //nolint:staticcheck // By design.
}

func TestLogAttrsSkipCtx(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)
	ctrl := gomock.NewController(t)

	h := NewMockHandler(ctrl)
	ctx := context.Background() //nolint:usetesting // LogAttrsSkip nil ctx → context.Background().
	h.EXPECT().Enabled(ctx, slog.LevelWarn).Return(true)
	h.EXPECT().Handle(ctx, gomock.Any()).Return(nil)
	slogx.LogAttrsSkip(nil, 1, h, slog.LevelWarn, "message", slog.Attr{Key: "ID", Value: slog.IntValue(18)}) //nolint:staticcheck // By design.
}
