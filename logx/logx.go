// Package logx builds JSON [slog] loggers that add context attributes and error stacks.
package logx

import (
	"context"
	"io"
	"log/slog"
	"os"
	"slices"

	"github.com/Diaszano/gocore/errorsx"
)

type attrsKey struct{}

// Options configures [New]. The zero value logs to stdout at Info level.
type Options struct {
	Writer io.Writer
	Level  slog.Leveler
	// Handlers also receive every record at Level or above, besides the JSON output.
	Handlers []slog.Handler
	// Attrs are added to every record, such as the service name.
	Attrs []slog.Attr
	// FromContext returns extra attributes for a record, such as trace IDs.
	FromContext func(context.Context) []slog.Attr
}

// New returns a JSON logger. Pass the context (InfoContext, ErrorContext) to get its attributes.
func New(opts Options) *slog.Logger {
	if opts.Writer == nil {
		opts.Writer = os.Stdout
	}
	if opts.Level == nil {
		opts.Level = slog.LevelInfo
	}
	json := slog.NewJSONHandler(opts.Writer, &slog.HandlerOptions{Level: opts.Level})
	out := slog.NewMultiHandler(append([]slog.Handler{json}, opts.Handlers...)...)
	return slog.New(&handler{
		Handler:     out.WithAttrs(opts.Attrs),
		level:       opts.Level,
		fromContext: opts.FromContext,
	})
}

// With returns a context whose attributes are added to every record logged with it.
func With(ctx context.Context, attrs ...slog.Attr) context.Context {
	current, _ := ctx.Value(attrsKey{}).([]slog.Attr)
	return context.WithValue(ctx, attrsKey{}, slices.Concat(current, attrs))
}

type handler struct {
	slog.Handler
	level       slog.Leveler
	fromContext func(context.Context) []slog.Attr
}

func (h *handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func (h *handler) Handle(ctx context.Context, record slog.Record) error {
	var stack string
	record.Attrs(func(a slog.Attr) bool {
		if err, ok := a.Value.Any().(error); ok {
			stack = errorsx.Stack(err)
		}
		return stack == ""
	})

	record = record.Clone()
	if stack != "" {
		record.AddAttrs(slog.String("stack", stack))
	}
	attrs, _ := ctx.Value(attrsKey{}).([]slog.Attr)
	record.AddAttrs(attrs...)
	if h.fromContext != nil {
		record.AddAttrs(h.fromContext(ctx)...)
	}
	return errorsx.Wrap(h.Handler.Handle(ctx, record))
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &handler{Handler: h.Handler.WithAttrs(attrs), level: h.level, fromContext: h.fromContext}
}

func (h *handler) WithGroup(name string) slog.Handler {
	return &handler{Handler: h.Handler.WithGroup(name), level: h.level, fromContext: h.fromContext}
}
