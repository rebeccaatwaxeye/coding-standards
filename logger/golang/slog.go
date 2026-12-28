package logger

import (
	"context"
	"log/slog"
	"runtime"
	"strconv"
	"strings"
)

// SlogLevelCritical is the slog level mapped to CRITICAL (§14.1). slog's
// standard levels top out at Error, so the contract's sixth level lives one
// step above it.
const SlogLevelCritical = slog.Level(12)

// SlogHandler returns a slog.Handler that forwards records to this logger,
// so code written against log/slog lands in the same sinks with the same
// contract:
//
//	log := logger.NewLogger(logger.Options{Module: "api"})
//	slogger := slog.New(log.SlogHandler())
//	slogger.Error("payment failed", "order_id", order.ID, "error", err)
//
// Level mapping: below Info → DEBUG, Info → INFO, Warn → WARN, Error →
// ERROR, >= SlogLevelCritical → CRITICAL. Attributes become the entry's
// data (group paths flattened with "."); the first error-valued attribute
// keyed "error" or "err" fills the entry's structured error, and top-level
// string attributes keyed "traceId"/"trace_id" or "operation"/"op" are
// promoted to the entry's trace and operation fields; when no trace
// attribute is present, a trace ID stored via WithTraceID on ctx is used.
// The record's call site becomes the entry location.
func (l *Logger) SlogHandler() slog.Handler {
	return &slogBridge{logger: l}
}

type slogBridge struct {
	logger *Logger
	attrs  []slog.Attr
	groups []string
}

func (b *slogBridge) Enabled(_ context.Context, level slog.Level) bool {
	return shouldLog(mapSlogLevel(level), resolveLevel(b.logger.explicit))
}

func (b *slogBridge) Handle(ctx context.Context, record slog.Record) error {
	meta := Meta{}
	data := map[string]any{}
	var add func(groups []string, a slog.Attr)
	add = func(groups []string, a slog.Attr) {
		if a.Equal(slog.Attr{}) {
			return
		}
		a.Value = a.Value.Resolve()
		if a.Value.Kind() == slog.KindGroup {
			// Groups flatten into dotted keys; an empty group key inlines.
			if a.Key != "" {
				groups = append(groups, a.Key)
			}
			for _, sub := range a.Value.Group() {
				add(groups, sub)
			}
			return
		}
		if len(groups) == 0 && a.Value.Kind() == slog.KindString {
			// Well-known top-level keys promote to the entry's contract fields.
			switch a.Key {
			case "traceId", "trace_id":
				if meta.TraceID == "" {
					meta.TraceID = a.Value.String()
					return
				}
			case "operation", "op":
				if meta.Operation == "" {
					meta.Operation = a.Value.String()
					return
				}
			}
		}
		key := strings.Join(append(append([]string{}, groups...), a.Key), ".")
		if err, ok := a.Value.Any().(error); ok {
			if (a.Key == "error" || a.Key == "err") && meta.Err == nil {
				meta.Err = err
				return
			}
			data[key] = err.Error()
			return
		}
		data[key] = a.Value.Any()
	}
	for _, a := range b.attrs {
		add(b.groups, a)
	}
	record.Attrs(func(a slog.Attr) bool {
		add(b.groups, a)
		return true
	})
	if meta.TraceID == "" {
		if traceID := TraceIDFromContext(ctx); traceID != "" {
			meta.TraceID = traceID
		}
	}
	if len(data) > 0 {
		meta.Data = data
	}
	b.logger.write(mapSlogLevel(record.Level), record.Message, &meta, recordLocation(record))
	return nil
}

func (b *slogBridge) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *b
	next.attrs = append(append([]slog.Attr{}, b.attrs...), attrs...)
	return &next
}

func (b *slogBridge) WithGroup(name string) slog.Handler {
	if name == "" {
		return b
	}
	next := *b
	next.groups = append(append([]string{}, b.groups...), name)
	return &next
}

func mapSlogLevel(level slog.Level) Level {
	switch {
	case level >= SlogLevelCritical:
		return LevelCritical
	case level >= slog.LevelError:
		return LevelError
	case level >= slog.LevelWarn:
		return LevelWarn
	case level >= slog.LevelInfo:
		return LevelInfo
	default:
		return LevelDebug
	}
}

// recordLocation derives "file:line" from the record's program counter —
// the slog call site.
func recordLocation(record slog.Record) string {
	if record.PC == 0 {
		return ""
	}
	frames := runtime.CallersFrames([]uintptr{record.PC})
	frame, _ := frames.Next()
	if frame.File == "" {
		return ""
	}
	return baseName(frame.File) + ":" + strconv.Itoa(frame.Line)
}
