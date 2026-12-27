package logx_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/Diaszano/gocore/errorsx"
	"github.com/Diaszano/gocore/logx"
)

func decode(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON %q: %v", buf.String(), err)
	}
	buf.Reset()
	return out
}

func TestNew(t *testing.T) {
	var buf bytes.Buffer
	log := logx.New(logx.Options{
		Writer: &buf,
		Attrs:  []slog.Attr{slog.String("service", "api")},
		FromContext: func(context.Context) []slog.Attr {
			return []slog.Attr{slog.String("trace_id", "abc")}
		},
	})

	log.Debug("hidden")
	if buf.Len() != 0 {
		t.Fatalf("debug was logged: %s", buf.String())
	}

	parent := logx.With(t.Context(), slog.String("request_id", "1"))
	child := logx.With(parent, slog.String("user_id", "2"))
	log.ErrorContext(child, "failed", "err", errorsx.Wrap(io.EOF))

	got := decode(t, &buf)
	for key, want := range map[string]string{
		"service": "api", "trace_id": "abc", "request_id": "1", "user_id": "2", "err": "EOF",
	} {
		if got[key] != want {
			t.Errorf("%s = %v, want %q", key, got[key], want)
		}
	}
	if stack, _ := got["stack"].(string); !strings.Contains(stack, "logx_test.TestNew") {
		t.Errorf("stack = %q", stack)
	}

	log.With("a", 1).WithGroup("g").InfoContext(parent, "derived", "err", io.EOF)
	got = decode(t, &buf)
	group, _ := got["g"].(map[string]any)
	if got["a"] != 1.0 || group["request_id"] != "1" || group["user_id"] != nil {
		t.Errorf("derived logger = %v", got)
	}
	if group["stack"] != nil {
		t.Errorf("untraced error got a stack: %v", group["stack"])
	}
}

func TestDefaults(t *testing.T) {
	if !logx.New(logx.Options{}).Enabled(t.Context(), slog.LevelInfo) {
		t.Error("Info must be enabled by default")
	}
}

func ExampleWith() {
	log := logx.New(logx.Options{Attrs: []slog.Attr{slog.String("service", "api")}})

	ctx := logx.With(context.Background(), slog.String("request_id", "42"))
	log.InfoContext(ctx, "request received")
}

func TestExtraHandlers(t *testing.T) {
	var stdout, extra bytes.Buffer
	log := logx.New(logx.Options{
		Writer: &stdout,
		Attrs:  []slog.Attr{slog.String("service", "api")},
		Handlers: []slog.Handler{
			slog.NewJSONHandler(&extra, &slog.HandlerOptions{Level: slog.LevelDebug}),
		},
	})

	log.Debug("hidden")
	if stdout.Len() != 0 || extra.Len() != 0 {
		t.Fatalf("below Level: %q, %q", stdout.String(), extra.String())
	}

	log.InfoContext(logx.With(t.Context(), slog.String("request_id", "1")), "sent")
	for _, buf := range []*bytes.Buffer{&stdout, &extra} {
		if got := decode(t, buf); got["service"] != "api" || got["request_id"] != "1" {
			t.Errorf("record = %v", got)
		}
	}
}
