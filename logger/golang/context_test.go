package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestTraceIDFromContext(t *testing.T) {
	if got := TraceIDFromContext(nil); got != "" { //nolint:staticcheck // testing nil ctx guard
		t.Errorf("nil ctx: got %q, want empty", got)
	}
	if got := TraceIDFromContext(context.Background()); got != "" {
		t.Errorf("empty ctx: got %q, want empty", got)
	}
	ctx := WithTraceID(context.Background(), "0123456789abcdef0123456789abcdef")
	if got := TraceIDFromContext(ctx); got != "0123456789abcdef0123456789abcdef" {
		t.Errorf("roundtrip: got %q", got)
	}
	ctx = WithTraceID(ctx, "fedcba9876543210fedcba9876543210")
	if got := TraceIDFromContext(ctx); got != "fedcba9876543210fedcba9876543210" {
		t.Errorf("override: got %q", got)
	}
	if got := TraceIDFromContext(WithTraceID(context.Background(), "")); got != "" {
		t.Errorf("empty trace id: got %q", got)
	}
}

func TestSlogPropagatesTraceIDFromContextToJSON(t *testing.T) {
	level := LevelDebug
	var buf bytes.Buffer
	log := NewLogger(Options{Module: "api", Level: &level, Sinks: []Sink{&jsonStreamSink{w: &buf}}})
	slogger := slog.New(log.SlogHandler())

	traceID := "0123456789abcdef0123456789abcdef"
	ctx := WithTraceID(context.Background(), traceID)
	slogger.InfoContext(ctx, "hello", "k", "v")

	line := strings.TrimSpace(buf.String())
	var payload map[string]any
	if err := json.Unmarshal([]byte(line), &payload); err != nil {
		t.Fatalf("invalid JSON line %q: %v", line, err)
	}
	if payload["traceId"] != traceID {
		t.Errorf("JSON traceId = %v, want %s", payload["traceId"], traceID)
	}
}

func TestSlogContextTraceIDRespectsExplicitAttr(t *testing.T) {
	ctx := WithTraceID(context.Background(), "ctx-trace")

	slogger, capture := newSlogCapture(LevelDebug)
	slogger.InfoContext(ctx, "x", "traceId", "attr-trace")
	slogger.InfoContext(ctx, "y", "trace_id", "attr-trace-2")

	entries := capture.all()
	if entries[0].TraceID != "attr-trace" || entries[1].TraceID != "attr-trace-2" {
		t.Errorf("explicit attrs must win, got %q and %q", entries[0].TraceID, entries[1].TraceID)
	}
}

func TestSlogContextTraceIDAlsoAppliesToStoredAttrsBridge(t *testing.T) {
	ctx := WithTraceID(context.Background(), "stored-trace")
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.With("service", "billing").InfoContext(ctx, "charge")

	entry := capture.all()[0]
	if entry.TraceID != "stored-trace" {
		t.Errorf("TraceID = %q, want stored-trace", entry.TraceID)
	}
	if !strings.Contains(FormatANSI(entry), "traceId=stored-trace") {
		t.Errorf("ANSI suffix must carry traceId, got %q", FormatANSI(entry))
	}
}

func TestSlogWithoutTraceIDOmitsTraceField(t *testing.T) {
	level := LevelDebug
	var buf bytes.Buffer
	log := NewLogger(Options{Module: "api", Level: &level, Sinks: []Sink{&jsonStreamSink{w: &buf}}})
	slogger := slog.New(log.SlogHandler())

	slogger.Info("plain")
	slogger.InfoContext(WithTraceID(context.Background(), ""), "empty-trace")
	slogger.InfoContext(context.Background(), "bg-ctx")

	if strings.Contains(buf.String(), "traceId") {
		t.Errorf("traceId must be omitted when absent, got:\n%s", buf.String())
	}
	if lines := strings.Count(strings.TrimSpace(buf.String()), "\n") + 1; lines != 3 {
		t.Errorf("expected 3 JSON lines, got %d", lines)
	}
}
