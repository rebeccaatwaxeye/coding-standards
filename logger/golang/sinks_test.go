package logger

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestConsoleSinkRoutesErrorAndCriticalToStderr(t *testing.T) {
	var out, errOut bytes.Buffer
	sink := &consoleSink{out: &out, errOut: &errOut}

	sink.Write(makeEntry(LevelError))
	sink.Write(makeEntry(LevelCritical))
	if out.Len() != 0 {
		t.Error("ERROR/CRITICAL must not go to stdout")
	}
	if errOut.Len() == 0 {
		t.Error("ERROR/CRITICAL must go to stderr")
	}
}

func TestConsoleSinkRoutesDebugInfoWarnToStdout(t *testing.T) {
	var out, errOut bytes.Buffer
	sink := &consoleSink{out: &out, errOut: &errOut}

	sink.Write(makeEntry(LevelDebug))
	sink.Write(makeEntry(LevelInfo))
	sink.Write(makeEntry(LevelWarn))
	if errOut.Len() != 0 {
		t.Error("DEBUG/INFO/WARN must not go to stderr")
	}
	want := FormatANSI(makeEntry(LevelDebug)) + FormatANSI(makeEntry(LevelInfo)) + FormatANSI(makeEntry(LevelWarn))
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestJSONSinkWritesOneLinePerEntry(t *testing.T) {
	var buf bytes.Buffer
	sink := &jsonStreamSink{w: &buf}
	sink.Write(makeEntry(LevelInfo))
	if got, want := buf.String(), FormatJSON(makeEntry(LevelInfo)); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestJSONFileSinkAppendsToFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "structured.jsonl")
	sink := JSONFileSink(path)
	sink.Write(makeEntry(LevelInfo))
	sink.Write(makeEntry(LevelError))

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := FormatJSON(makeEntry(LevelInfo)) + FormatJSON(makeEntry(LevelError))
	if string(content) != want {
		t.Errorf("got %q, want %q", content, want)
	}
}

func TestJSONFileSinkDefaultsPath(t *testing.T) {
	sink := JSONFileSink("").(*jsonFileSink)
	if sink.path != filepath.Join("logs", "structured.jsonl") {
		t.Errorf("default path = %q", sink.path)
	}
}

func TestJSONFileSinkWriteFailureDoesNotPanic(t *testing.T) {
	// A regular file where the directory should be makes every write fail.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	sink := JSONFileSink(filepath.Join(blocker, "structured.jsonl"))
	sink.Write(makeEntry(LevelInfo)) // must not panic; reports to stderr
}

func TestAppendLineAppends(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.log")
	if err := appendLine(path, "one\n"); err != nil {
		t.Fatal(err)
	}
	if err := appendLine(path, "two\n"); err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(path)
	if string(content) != "one\ntwo\n" {
		t.Errorf("got %q", content)
	}
}
