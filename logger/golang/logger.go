// Package logger is the Go reference implementation of the Nocturna
// structured-logging contract (§14) — six levels, mandatory redaction, and
// console/file/JSON sinks producing byte-identical output to
// @nocturna/logger and the other language implementations.
//
// Create a logger once per module and inject it — loggers are constructed,
// not global singletons, so tests can substitute a capture sink:
//
//	log := logger.NewLogger(logger.Options{Module: "api"})
//
//	log.Info("server listening")
//	log.ErrorWith("DB connection failed", logger.Meta{Err: dbErr})
//
// For idiomatic slog integration, see Logger.SlogHandler; for the §14.8
// fail-loud panic handler, see Logger.Recover.
package logger

import (
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Logger is the instance returned by NewLogger. Log is the shorthand for
// Info.
type Logger struct {
	module   string
	explicit *Level
	patterns []*regexp.Regexp

	mu       sync.Mutex
	sinks    []Sink
	disabled map[int]bool
}

// NewLogger creates a structured logger (§14.3).
//
//   - Module name bound once at creation — not repeated per call.
//   - Calls are silenced when the entry level < configured minimum.
//   - Redaction runs before every sink, always on.
//   - The logger never panics; a panicking sink is reported to stderr and
//     disabled.
func NewLogger(opts Options) *Logger {
	sinks := opts.Sinks
	if sinks == nil {
		sinks = []Sink{ConsoleSink()}
	}
	return &Logger{
		module:   opts.Module,
		explicit: opts.Level,
		patterns: buildPatterns(opts.RedactAdditionalPatterns, !opts.DisableDefaultRedaction),
		sinks:    append([]Sink(nil), sinks...),
		disabled: make(map[int]bool),
	}
}

// Module returns the module name bound to this logger instance.
func (l *Logger) Module() string {
	return l.module
}

// Log is the shorthand for Info.
func (l *Logger) Log(message string) { l.write(LevelInfo, message, nil, callerLocation()) }

func (l *Logger) Debug(message string) { l.write(LevelDebug, message, nil, callerLocation()) }
func (l *Logger) Info(message string)  { l.write(LevelInfo, message, nil, callerLocation()) }
func (l *Logger) Warn(message string)  { l.write(LevelWarn, message, nil, callerLocation()) }
func (l *Logger) Error(message string) { l.write(LevelError, message, nil, callerLocation()) }

func (l *Logger) Critical(message string) {
	l.write(LevelCritical, message, nil, callerLocation())
}

func (l *Logger) DebugWith(message string, meta Meta) {
	l.write(LevelDebug, message, &meta, callerLocation())
}

func (l *Logger) InfoWith(message string, meta Meta) {
	l.write(LevelInfo, message, &meta, callerLocation())
}

func (l *Logger) WarnWith(message string, meta Meta) {
	l.write(LevelWarn, message, &meta, callerLocation())
}

func (l *Logger) ErrorWith(message string, meta Meta) {
	l.write(LevelError, message, &meta, callerLocation())
}

func (l *Logger) CriticalWith(message string, meta Meta) {
	l.write(LevelCritical, message, &meta, callerLocation())
}

// Dispose disposes all sinks that implement interface{ Dispose() }. Call on
// shutdown. It never panics.
func (l *Logger) Dispose() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, sink := range l.sinks {
		if d, ok := sink.(interface{ Dispose() }); ok {
			func() {
				defer func() { _ = recover() }() // the logger never throws
				d.Dispose()
			}()
		}
	}
}

func (l *Logger) write(level Level, message string, meta *Meta, location string) {
	if !shouldLog(level, resolveLevel(l.explicit)) {
		return
	}
	l.dispatch(l.buildEntry(level, message, meta, location))
}

// dispatch redacts the entry (always, before every sink) and fans it out.
// A panicking sink is reported to stderr and permanently disabled.
func (l *Logger) dispatch(entry Entry) {
	entry.Data = redactData(entry.Data, l.patterns)

	l.mu.Lock()
	defer l.mu.Unlock()
	for i, sink := range l.sinks {
		if l.disabled[i] {
			continue
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					l.disabled[i] = true
					stderrf("[logger/%s] sink failed: %v", l.module, r)
				}
			}()
			sink.Write(entry)
		}()
	}
}

func (l *Logger) buildEntry(level Level, message string, meta *Meta, location string) Entry {
	entry := Entry{
		Timestamp: timestampNow(),
		Level:     level,
		Module:    l.module,
		Message:   message,
		Location:  location,
	}
	if meta != nil {
		entry.TraceID = meta.TraceID
		entry.Operation = meta.Operation
		entry.Data = normalizeData(meta.Data)
		entry.Error = NormaliseError(meta.Err)
	}
	return entry
}

// timestampNow mirrors the reference format: DD-MM-YYYY HH:MM:SS local time.
func timestampNow() string {
	return time.Now().Format("02-01-2006 15:04:05")
}

// callerLocation returns the caller "file:line" (basename only), mirroring
// the TS output shape. It scans the stack for the first frame that is
// neither the runtime (panic machinery sits between a deferred Recover and
// the panicking function) nor the logger's own plumbing — the same
// first-non-logger-frame scan the TypeScript reference performs.
func callerLocation() string {
	for skip := 2; skip < 32; skip++ {
		pc, file, line, ok := runtime.Caller(skip)
		if !ok {
			break
		}
		if isRuntimeFrame(pc) || isInternalFile(file) {
			continue
		}
		return baseName(file) + ":" + strconv.Itoa(line)
	}
	return ""
}

func isRuntimeFrame(pc uintptr) bool {
	fn := runtime.FuncForPC(pc)
	return fn != nil && strings.HasPrefix(fn.Name(), "runtime.")
}

// isInternalFile matches the logger's own call-site plumbing. The path must
// mention logger/golang so a consumer's own logger.go is never skipped.
func isInternalFile(file string) bool {
	if !strings.Contains(file, "logger/golang") && !strings.Contains(file, `logger\golang`) {
		return false
	}
	switch baseName(file) {
	case "logger.go", "handlers.go", "slog.go":
		return true
	}
	return false
}

// baseName strips the directory on both slash conventions, mirroring the
// TS/Rust ports (which split on / and \ regardless of platform).
func baseName(path string) string {
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '/' || path[i] == '\\' {
			start = i + 1
		}
	}
	return path[start:]
}

func stderrf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}
