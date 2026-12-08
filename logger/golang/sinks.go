package logger

import (
	"io"
	"os"
	"path/filepath"
)

// consoleSink — ANSI-coloured output (terminal). ERROR and CRITICAL go to
// stderr; everything else to stdout. This is the default sink when none is
// provided. Output is byte-identical to @nocturna/logger's console sink.
type consoleSink struct {
	out    io.Writer
	errOut io.Writer
}

// ConsoleSink creates the console sink. This is the default sink when none
// is provided.
func ConsoleSink() Sink {
	return &consoleSink{out: os.Stdout, errOut: os.Stderr}
}

func (s *consoleSink) Write(e Entry) {
	line := FormatANSI(e)
	if e.Level == LevelError || e.Level == LevelCritical {
		_, _ = io.WriteString(s.errOut, line)
	} else {
		_, _ = io.WriteString(s.out, line)
	}
}

// jsonStreamSink — one JSON object per line (JSONL) to a stream. Use in
// containerised services where the platform collects logs (§14.5).
type jsonStreamSink struct {
	w io.Writer
}

// JSONSink creates the structured JSON sink writing to stdout.
func JSONSink() Sink {
	return &jsonStreamSink{w: os.Stdout}
}

func (s *jsonStreamSink) Write(e Entry) {
	_, _ = io.WriteString(s.w, FormatJSON(e))
}

// jsonFileSink appends JSONL to a file. Write failures are reported to
// stderr and the sink carries on — the logger must never crash the app.
type jsonFileSink struct {
	path string
}

// JSONFileSink creates the structured JSON sink writing to path
// (default "logs/structured.jsonl"). The directory is created on first
// write; write failures are reported to stderr.
func JSONFileSink(path string) Sink {
	if path == "" {
		path = filepath.Join("logs", "structured.jsonl")
	}
	return &jsonFileSink{path: path}
}

func (s *jsonFileSink) Write(e Entry) {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		stderrf("[logger/json] write failed: %v", err)
		return
	}
	if err := appendLine(s.path, FormatJSON(e)); err != nil {
		stderrf("[logger/json] write failed: %v", err)
	}
}

func appendLine(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(line); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
