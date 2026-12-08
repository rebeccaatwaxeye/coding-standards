package logger

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
)

// captureSink is the test Sink that records entries instead of writing them.
type captureSink struct {
	mu      sync.Mutex
	entries []Entry
}

func (s *captureSink) Write(e Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append(s.entries, e)
}

func (s *captureSink) all() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Entry(nil), s.entries...)
}

func newTestLogger(sinks ...Sink) (*Logger, *captureSink) {
	capture := &captureSink{}
	if len(sinks) == 0 {
		sinks = []Sink{capture}
	} else {
		sinks = append(sinks, capture)
	}
	level := LevelDebug
	return NewLogger(Options{Module: "api", Level: &level, Sinks: sinks}), capture
}

func TestWriteFiltersBelowMinimum(t *testing.T) {
	capture := &captureSink{}
	level := LevelError
	log := NewLogger(Options{Module: "api", Level: &level, Sinks: []Sink{capture}})

	log.Debug("dropped")
	log.Info("dropped")
	log.Warn("dropped")
	log.Error("kept")
	log.Critical("kept")

	entries := capture.all()
	if len(entries) != 2 {
		t.Fatalf("got %d entries", len(entries))
	}
	if entries[0].Level != LevelError || entries[1].Level != LevelCritical {
		t.Errorf("got levels %s, %s", entries[0].Level, entries[1].Level)
	}
}

func TestSilentSuppressesEverything(t *testing.T) {
	capture := &captureSink{}
	level := LevelSilent
	log := NewLogger(Options{Module: "api", Level: &level, Sinks: []Sink{capture}})
	log.Critical("dropped")
	if len(capture.all()) != 0 {
		t.Error("SILENT must suppress everything")
	}
}

func TestRedactionRunsBeforeSinks(t *testing.T) {
	log, capture := newTestLogger()
	log.InfoWith("login", Meta{Data: map[string]any{"password": "hunter2", "user": "alice"}})

	entries := capture.all()
	if len(entries) != 1 {
		t.Fatalf("got %d entries", len(entries))
	}
	data, ok := entries[0].Data.(map[string]any)
	if !ok {
		t.Fatalf("data is %T", entries[0].Data)
	}
	if data["password"] != "[REDACTED]" {
		t.Errorf("password = %v", data["password"])
	}
	if data["user"] != "alice" {
		t.Errorf("user = %v", data["user"])
	}
}

func TestErrorIsNormalisedWithStack(t *testing.T) {
	log, capture := newTestLogger()
	log.ErrorWith("payment failed", Meta{Err: errors.New("boom")})

	entry := capture.all()[0]
	if entry.Error == nil {
		t.Fatal("no error on entry")
	}
	if entry.Error.Name != "errorString" {
		t.Errorf("name = %q", entry.Error.Name)
	}
	if entry.Error.Message != "boom" {
		t.Errorf("message = %q", entry.Error.Message)
	}
	if entry.Error.Stack == "" {
		t.Error("stack must be preserved")
	}
}

type codedError struct{}

func (codedError) Error() string     { return "denied" }
func (codedError) ErrorCode() string { return "EACCES" }

func TestErrorCodeComesFromChain(t *testing.T) {
	log, capture := newTestLogger()
	log.ErrorWith("fs failed", Meta{Err: fmt.Errorf("open config: %w", codedError{})})

	entry := capture.all()[0]
	if entry.Error.Code != "EACCES" {
		t.Errorf("code = %q", entry.Error.Code)
	}
	if entry.Error.Message != "open config: denied" {
		t.Errorf("message = %q", entry.Error.Message)
	}
}

func TestLocationPointsAtCaller(t *testing.T) {
	log, capture := newTestLogger()
	log.Info("here")
	entry := capture.all()[0]
	if !strings.HasPrefix(entry.Location, "logger_test.go:") {
		t.Errorf("location = %q", entry.Location)
	}
}

func TestLogIsShorthandForInfo(t *testing.T) {
	log, capture := newTestLogger()
	log.Log("shorthand")
	entry := capture.all()[0]
	if entry.Level != LevelInfo || entry.Message != "shorthand" {
		t.Errorf("got %s %q", entry.Level, entry.Message)
	}
}

func TestMetaMapping(t *testing.T) {
	log, capture := newTestLogger()
	log.InfoWith("placed", Meta{
		TraceID:   "t-1",
		Operation: "checkout",
		Data:      map[string]any{"orderId": 42},
	})
	entry := capture.all()[0]
	if entry.TraceID != "t-1" || entry.Operation != "checkout" {
		t.Errorf("got traceId=%q op=%q", entry.TraceID, entry.Operation)
	}
	if entry.Timestamp == "" {
		t.Error("timestamp must be injected")
	}
}

type panickingSink struct{ calls int }

func (s *panickingSink) Write(Entry) {
	s.calls++
	panic("sink exploded")
}

func TestPanickingSinkIsDisabledAndNeverPropagates(t *testing.T) {
	bad := &panickingSink{}
	log, capture := newTestLogger(bad)

	log.Info("one")
	log.Info("two")

	if bad.calls != 1 {
		t.Errorf("panicking sink called %d times — must be disabled after the first failure", bad.calls)
	}
	if len(capture.all()) != 2 {
		t.Error("healthy sink must keep receiving entries")
	}
}

type disposableSink struct {
	captureSink
	disposed bool
}

func (s *disposableSink) Dispose() { s.disposed = true }

type panickingDisposeSink struct{ captureSink }

func (s *panickingDisposeSink) Dispose() { panic("dispose exploded") }

func TestDisposeCallsSinkDisposeAndNeverPanics(t *testing.T) {
	disposable := &disposableSink{}
	log, _ := newTestLogger(disposable, &panickingDisposeSink{})
	log.Dispose()
	if !disposable.disposed {
		t.Error("Dispose not called")
	}
}

func TestModuleIsBound(t *testing.T) {
	log, _ := newTestLogger()
	if log.Module() != "api" {
		t.Errorf("module = %q", log.Module())
	}
}

func TestNilSinksDefaultToConsole(t *testing.T) {
	level := LevelDebug
	log := NewLogger(Options{Module: "api", Level: &level})
	if len(log.sinks) != 1 {
		t.Fatalf("got %d sinks", len(log.sinks))
	}
	if _, ok := log.sinks[0].(*consoleSink); !ok {
		t.Errorf("default sink is %T", log.sinks[0])
	}
}

func TestAdditionalRedactionPatterns(t *testing.T) {
	capture := &captureSink{}
	level := LevelDebug
	log := NewLogger(Options{
		Module:                   "api",
		Level:                    &level,
		Sinks:                    []Sink{capture},
		RedactAdditionalPatterns: []string{"internal_id"},
	})
	log.InfoWith("x", Meta{Data: map[string]any{"internal_id": "abc", "password": "def"}})
	data := capture.all()[0].Data.(map[string]any)
	if data["internal_id"] != "[REDACTED]" || data["password"] != "[REDACTED]" {
		t.Errorf("data = %v", data)
	}
}

func TestDataStructIsJSONNormalised(t *testing.T) {
	log, capture := newTestLogger()
	log.InfoWith("x", Meta{Data: struct {
		Token string `json:"token"`
		Name  string `json:"name"`
	}{Token: "abc", Name: "alice"}})
	data, ok := capture.all()[0].Data.(map[string]any)
	if !ok {
		t.Fatalf("data is %T — structs must normalise to JSON shapes", capture.all()[0].Data)
	}
	if data["token"] != "[REDACTED]" {
		t.Errorf("struct fields must be redacted by json key, got %v", data["token"])
	}
}
