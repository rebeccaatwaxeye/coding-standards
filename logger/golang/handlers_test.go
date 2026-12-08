package logger

import (
	"strings"
	"testing"
	"time"
)

func stubExit(t *testing.T) *int {
	t.Helper()
	exited := -1
	originalExit, originalDelay := exitProcess, flushDelay
	exitProcess = func(code int) { exited = code }
	flushDelay = 0
	t.Cleanup(func() {
		exitProcess = originalExit
		flushDelay = originalDelay
	})
	return &exited
}

func TestRecoverLogsCriticalAndExitsNonZero(t *testing.T) {
	exited := stubExit(t)
	log, capture := newTestLogger()

	func() {
		defer log.Recover()
		panic("boom")
	}()

	if *exited != 1 {
		t.Errorf("exit code = %d, want 1", *exited)
	}
	entries := capture.all()
	if len(entries) != 1 {
		t.Fatalf("got %d entries", len(entries))
	}
	entry := entries[0]
	if entry.Level != LevelCritical {
		t.Errorf("level = %s", entry.Level)
	}
	if entry.Message != "Uncaught panic — process cannot continue" {
		t.Errorf("message = %q", entry.Message)
	}
	if entry.Error == nil || entry.Error.Name != "Panic" || entry.Error.Message != "boom" {
		t.Errorf("error = %+v", entry.Error)
	}
	if entry.Error.Stack == "" {
		t.Error("stack must be captured")
	}
	data := entry.Data.(map[string]any)
	if data["type"] != "panic" {
		t.Errorf("data = %v", data)
	}
}

func TestRecoverWithoutPanicDoesNothing(t *testing.T) {
	exited := stubExit(t)
	log, capture := newTestLogger()

	func() {
		defer log.Recover()
	}()

	if *exited != -1 {
		t.Error("must not exit without a panic")
	}
	if len(capture.all()) != 0 {
		t.Error("must not log without a panic")
	}
}

func TestRecoverExitsEvenWhenLoggingIsSilenced(t *testing.T) {
	exited := stubExit(t)
	capture := &captureSink{}
	level := LevelSilent
	log := NewLogger(Options{Module: "boot", Level: &level, Sinks: []Sink{capture}})

	func() {
		defer log.Recover()
		panic("boom")
	}()

	if *exited != 1 {
		t.Error("a dying process exits regardless of the log level")
	}
	if len(capture.all()) != 0 {
		t.Error("SILENT suppresses the entry itself")
	}
}

func TestRecoverFlushDelayIsHonoured(t *testing.T) {
	originalExit, originalDelay := exitProcess, flushDelay
	defer func() { exitProcess, flushDelay = originalExit, originalDelay }()
	exitProcess = func(int) {}
	flushDelay = 30 * time.Millisecond

	log, _ := newTestLogger()
	start := time.Now()
	func() {
		defer log.Recover()
		panic("boom")
	}()
	if time.Since(start) < 30*time.Millisecond {
		t.Error("sinks must get the flush window before exit")
	}
}

func TestRecoverLocationPointsAtPanickingFunction(t *testing.T) {
	stubExit(t)
	log, capture := newTestLogger()

	func() {
		defer log.Recover()
		panic("boom")
	}()

	entry := capture.all()[0]
	if !strings.HasPrefix(entry.Location, "handlers_test.go:") {
		t.Errorf("location = %q", entry.Location)
	}
}
