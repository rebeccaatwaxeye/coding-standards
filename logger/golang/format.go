package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Formatters shared by the sinks (§14.5). Byte-for-byte identical to
// @nocturna/logger's formats — the parity fixtures in the tests of every
// language's package assert this.

const levelPad = 8 // widest is "CRITICAL" = 8 chars

func levelIcon(level Level) string {
	switch level {
	case LevelDebug:
		return "\U0001f41b" // 🐛
	case LevelInfo:
		return "ℹ️"
	case LevelWarn:
		return "⚠️"
	case LevelError:
		return "❌"
	case LevelCritical:
		return "\U0001f525" // 🔥
	default:
		return ""
	}
}

func levelANSI(level Level) string {
	switch level {
	case LevelDebug:
		return "\x1b[36m" // cyan
	case LevelInfo:
		return "\x1b[32m" // green
	case LevelWarn:
		return "\x1b[33m" // yellow
	case LevelError:
		return "\x1b[31m" // red
	case LevelCritical:
		return "\x1b[35m" // magenta
	default:
		return ""
	}
}

const (
	ansiReset = "\x1b[0m"
	ansiDim   = "\x1b[2m"
	ansiBold  = "\x1b[1m"
)

func padLevel(level Level) string {
	return fmt.Sprintf("%-*s", levelPad, level.String())
}

func locationPrefix(e Entry) string {
	if e.Location == "" {
		return ""
	}
	return "/" + e.Location
}

// metaSuffix builds the ` {traceId=x, op=y, error=z}` suffix — the fixed
// order mirrors the TypeScript reference.
func metaSuffix(e Entry) string {
	var parts []string
	if e.TraceID != "" {
		parts = append(parts, "traceId="+e.TraceID)
	}
	if e.Operation != "" {
		parts = append(parts, "op="+e.Operation)
	}
	if e.Error != nil {
		parts = append(parts, "error="+e.Error.Message)
	}
	if len(parts) == 0 {
		return ""
	}
	return " {" + strings.Join(parts, ", ") + "}"
}

// FormatPlainText is the plain-text format for file sinks.
// Format: `[2026-08-29 14:05:32] [ERROR  ] [module/file:line] message {meta}`
func FormatPlainText(e Entry) string {
	tag := e.Module + locationPrefix(e)
	return "[" + e.Timestamp + "] [" + padLevel(e.Level) + "] [" + tag + "] " +
		e.Message + metaSuffix(e) + "\n"
}

// FormatJSON is the one-liner JSON format for structured output (containers,
// log aggregators). Each line is a complete JSON object — safe for log
// streaming. Key order is fixed: ts, level, module, msg, loc, traceId, op,
// data, error.
func FormatJSON(e Entry) string {
	var b strings.Builder
	b.WriteString(`{"ts":`)
	writeJSONValue(&b, e.Timestamp)
	b.WriteString(`,"level":`)
	writeJSONValue(&b, e.Level.String())
	b.WriteString(`,"module":`)
	writeJSONValue(&b, e.Module)
	b.WriteString(`,"msg":`)
	writeJSONValue(&b, e.Message)
	if e.Location != "" {
		b.WriteString(`,"loc":`)
		writeJSONValue(&b, e.Location)
	}
	if e.TraceID != "" {
		b.WriteString(`,"traceId":`)
		writeJSONValue(&b, e.TraceID)
	}
	if e.Operation != "" {
		b.WriteString(`,"op":`)
		writeJSONValue(&b, e.Operation)
	}
	if e.Data != nil {
		b.WriteString(`,"data":`)
		writeJSONValue(&b, e.Data)
	}
	if e.Error != nil {
		b.WriteString(`,"error":{"name":`)
		writeJSONValue(&b, e.Error.Name)
		b.WriteString(`,"message":`)
		writeJSONValue(&b, e.Error.Message)
		if e.Error.Stack != "" {
			b.WriteString(`,"stack":`)
			writeJSONValue(&b, e.Error.Stack)
		}
		if e.Error.Code != "" {
			b.WriteString(`,"code":`)
			writeJSONValue(&b, e.Error.Code)
		}
		b.WriteString("}")
	}
	b.WriteString("}\n")
	return b.String()
}

// writeJSONValue encodes one value without HTML escaping so output matches
// JSON.stringify / serde_json byte-for-byte (`<`, `>`, `&` stay literal).
func writeJSONValue(b *strings.Builder, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		b.WriteString(`""`)
		return
	}
	b.WriteString(strings.TrimSuffix(buf.String(), "\n"))
}

// FormatANSI is the ANSI-formatted console line (terminal).
// `[01-02-2026 14:05:32] 🔥 CRITICAL [module/file:12] message`
func FormatANSI(e Entry) string {
	return ansiDim + "[" + e.Timestamp + "]" + ansiReset + " " +
		levelANSI(e.Level) + ansiBold + levelIcon(e.Level) + " " + padLevel(e.Level) + ansiReset + " " +
		ansiBold + e.Module + locationPrefix(e) + ansiReset + " " +
		e.Message + metaSuffix(e) + "\n"
}
