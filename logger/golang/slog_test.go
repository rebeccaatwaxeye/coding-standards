package logger

import (
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func newSlogCapture(level Level) (*slog.Logger, *captureSink) {
	capture := &captureSink{}
	log := NewLogger(Options{Module: "api", Level: &level, Sinks: []Sink{capture}})
	return slog.New(log.SlogHandler()), capture
}

func TestSlogLevelsMapToContractLevels(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)

	slogger.Debug("d")
	slogger.Info("i")
	slogger.Warn("w")
	slogger.Error("e")
	slogger.Log(nil, SlogLevelCritical, "c") //nolint:staticcheck // nil ctx is fine for the bridge

	entries := capture.all()
	want := []Level{LevelDebug, LevelInfo, LevelWarn, LevelError, LevelCritical}
	if len(entries) != len(want) {
		t.Fatalf("got %d entries", len(entries))
	}
	for i, level := range want {
		if entries[i].Level != level {
			t.Errorf("entry %d: got %s, want %s", i, entries[i].Level, level)
		}
	}
}

func TestSlogAttrsBecomeData(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Info("placed", "order_id", 42, "status", "ok")

	entry := capture.all()[0]
	data := entry.Data.(map[string]any)
	if data["order_id"] != json.Number("42") || data["status"] != "ok" {
		t.Errorf("data = %v", data)
	}
}

func TestSlogErrorAttrFillsStructuredError(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Error("payment failed", "order_id", 7, "error", errors.New("boom"))

	entry := capture.all()[0]
	if entry.Error == nil || entry.Error.Message != "boom" {
		t.Fatalf("error = %+v", entry.Error)
	}
	data := entry.Data.(map[string]any)
	if _, ok := data["error"]; ok {
		t.Error("the error attr must not be duplicated into data")
	}
	if data["order_id"] != json.Number("7") {
		t.Errorf("data = %v", data)
	}
}

func TestSlogNonErrorKeyErrorValuesBecomeStrings(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Info("x", "cause", errors.New("boom"))
	data := capture.all()[0].Data.(map[string]any)
	if data["cause"] != "boom" {
		t.Errorf("data = %v", data)
	}
}

func TestSlogPromotesWellKnownKeys(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Info("x", "trace_id", "t-9", "op", "checkout", "k", "v")

	entry := capture.all()[0]
	if entry.TraceID != "t-9" || entry.Operation != "checkout" {
		t.Errorf("traceId=%q op=%q", entry.TraceID, entry.Operation)
	}
	data := entry.Data.(map[string]any)
	if _, ok := data["trace_id"]; ok {
		t.Error("promoted keys must not duplicate into data")
	}
	if data["k"] != "v" {
		t.Errorf("data = %v", data)
	}
}

func TestSlogGroupedWellKnownKeysStayInData(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Info("x", slog.Group("req", slog.String("trace_id", "inner")))

	entry := capture.all()[0]
	if entry.TraceID != "" {
		t.Errorf("grouped keys must not promote, traceId=%q", entry.TraceID)
	}
	data := entry.Data.(map[string]any)
	if data["req.trace_id"] != "inner" {
		t.Errorf("data = %v", data)
	}
}

func TestSlogGroupsFlattenWithDots(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.WithGroup("req").Info("x", "id", 7)
	data := capture.all()[0].Data.(map[string]any)
	if data["req.id"] != json.Number("7") {
		t.Errorf("data = %v", data)
	}
}

func TestSlogGroupAttrsFlattenRecursively(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Info("upload attempt", slog.Group("http",
		slog.String("path", "/api/v1/apps"),
		slog.Group("auth", slog.String("scheme", "bearer")),
	))

	data := capture.all()[0].Data.(map[string]any)
	if data["http.path"] != "/api/v1/apps" {
		t.Errorf("data = %v", data)
	}
	if data["http.auth.scheme"] != "bearer" {
		t.Errorf("nested groups must flatten recursively, data = %v", data)
	}
	if _, ok := data["http"]; ok {
		t.Errorf("group must not appear as a nested value, data = %v", data)
	}
}

func TestSlogEmptyGroupKeyInlines(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Info("x", slog.Group("", slog.String("k", "v")))
	data := capture.all()[0].Data.(map[string]any)
	if data["k"] != "v" {
		t.Errorf("empty group key must inline its attrs, data = %v", data)
	}
}

func TestSlogGroupKeysAreRedacted(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Info("x", slog.Group("http", slog.String("authorization", "Bearer abc")))
	data := capture.all()[0].Data.(map[string]any)
	if data["http.authorization"] != "[REDACTED]" {
		t.Errorf("flattened keys must still redact, data = %v", data)
	}
}

func TestSlogWithAttrsMergeWithRecordAttrs(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.With("service", "api").Info("x", "k", "v")
	data := capture.all()[0].Data.(map[string]any)
	if data["service"] != "api" || data["k"] != "v" {
		t.Errorf("data = %v", data)
	}
}

func TestSlogLocationComesFromRecordPC(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Info("here")
	entry := capture.all()[0]
	if !strings.HasPrefix(entry.Location, "slog_test.go:") {
		t.Errorf("location = %q", entry.Location)
	}
}

func TestSlogEnabledRespectsLoggerLevel(t *testing.T) {
	slogger, capture := newSlogCapture(LevelError)
	slogger.Debug("dropped")
	slogger.Info("dropped")
	slogger.Error("kept")
	if len(capture.all()) != 1 {
		t.Errorf("got %d entries", len(capture.all()))
	}
}

func TestSlogAttrsAreRedacted(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Info("x", "token", "abc")
	data := capture.all()[0].Data.(map[string]any)
	if data["token"] != "[REDACTED]" {
		t.Errorf("data = %v", data)
	}
}

func TestSlogModuleIsTheLoggers(t *testing.T) {
	slogger, capture := newSlogCapture(LevelDebug)
	slogger.Info("x")
	if capture.all()[0].Module != "api" {
		t.Errorf("module = %q", capture.all()[0].Module)
	}
}
