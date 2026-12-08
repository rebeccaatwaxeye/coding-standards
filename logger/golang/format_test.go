package logger

import (
	"encoding/json"
	"strings"
	"testing"
)

// Parity fixtures — the same expected strings are asserted in every
// language's test suite (§14.9). Byte-for-byte, not parsed.

func makeEntry(level Level) Entry {
	return Entry{
		Timestamp: "01-02-2026 14:05:32",
		Level:     level,
		Module:    "api",
		Message:   "server listening",
	}
}

func TestPlainTextFormatsTimestampPaddedLevelTagMessage(t *testing.T) {
	entry := makeEntry(LevelInfo)
	entry.Location = "server.go:42"
	want := "[01-02-2026 14:05:32] [INFO    ] [api/server.go:42] server listening\n"
	if got := FormatPlainText(entry); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPlainTextPadsCriticalToEightChars(t *testing.T) {
	if got := FormatPlainText(makeEntry(LevelCritical)); !strings.Contains(got, "[CRITICAL]") {
		t.Errorf("missing [CRITICAL] in %q", got)
	}
}

func TestPlainTextOmitsLocationWhenAbsent(t *testing.T) {
	want := "[01-02-2026 14:05:32] [INFO    ] [api] server listening\n"
	if got := FormatPlainText(makeEntry(LevelInfo)); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPlainTextAppendsMetaSuffix(t *testing.T) {
	entry := makeEntry(LevelInfo)
	entry.TraceID = "abc"
	entry.Operation = "boot"
	entry.Error = &Error{Name: "Error", Message: "boom"}
	got := FormatPlainText(entry)
	if !strings.HasSuffix(strings.TrimRight(got, "\n"), "{traceId=abc, op=boot, error=boom}") {
		t.Errorf("missing meta suffix in %q", got)
	}
}

func TestJSONEmitsCoreFieldsInFixedOrder(t *testing.T) {
	want := `{"ts":"01-02-2026 14:05:32","level":"INFO","module":"api","msg":"server listening"}` + "\n"
	if got := FormatJSON(makeEntry(LevelInfo)); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestJSONOmitsOptionalFieldsWhenAbsent(t *testing.T) {
	line := FormatJSON(makeEntry(LevelInfo))
	for _, key := range []string{`"loc"`, `"traceId"`, `"op"`, `"data"`, `"error"`} {
		if strings.Contains(line, key) {
			t.Errorf("unexpected %s in %q", key, line)
		}
	}
}

func TestJSONIncludesOptionalFieldsWhenPresent(t *testing.T) {
	entry := makeEntry(LevelError)
	entry.Location = "a.go:1"
	entry.TraceID = "t1"
	entry.Operation = "op1"
	entry.Data = map[string]any{"x": json.Number("1")}
	entry.Error = &Error{Name: "Error", Message: "boom"}
	want := `{"ts":"01-02-2026 14:05:32","level":"ERROR","module":"api","msg":"server listening",` +
		`"loc":"a.go:1","traceId":"t1","op":"op1","data":{"x":1},` +
		`"error":{"name":"Error","message":"boom"}}` + "\n"
	if got := FormatJSON(entry); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestJSONErrorIncludesStackAndCodeWhenPresent(t *testing.T) {
	entry := makeEntry(LevelError)
	entry.Error = &Error{Name: "PathError", Message: "denied", Stack: "trace", Code: "EACCES"}
	want := `"error":{"name":"PathError","message":"denied","stack":"trace","code":"EACCES"}`
	if got := FormatJSON(entry); !strings.Contains(got, want) {
		t.Errorf("missing %q in %q", want, got)
	}
}

func TestJSONDoesNotHTMLEscape(t *testing.T) {
	entry := makeEntry(LevelInfo)
	entry.Message = `a<b> & "c"`
	want := `"msg":"a<b> & \"c\""`
	if got := FormatJSON(entry); !strings.Contains(got, want) {
		t.Errorf("missing %q in %q", want, got)
	}
}

func TestANSIWrapsTimestampInDimCodes(t *testing.T) {
	line := FormatANSI(makeEntry(LevelInfo))
	if !strings.Contains(line, "\x1b[2m[01-02-2026 14:05:32]\x1b[0m") {
		t.Errorf("missing dim timestamp in %q", line)
	}
}

func TestANSIMapsEachLevelToColourAndIcon(t *testing.T) {
	cases := []struct {
		level Level
		ansi  string
		icon  string
	}{
		{LevelDebug, "\x1b[36m", "\U0001f41b"},
		{LevelInfo, "\x1b[32m", "ℹ️"},
		{LevelWarn, "\x1b[33m", "⚠️"},
		{LevelError, "\x1b[31m", "❌"},
		{LevelCritical, "\x1b[35m", "\U0001f525"},
	}
	for _, tc := range cases {
		line := FormatANSI(makeEntry(tc.level))
		if !strings.Contains(line, tc.ansi) {
			t.Errorf("missing colour %q for %s", tc.ansi, tc.level)
		}
		if !strings.Contains(line, tc.icon) {
			t.Errorf("missing icon %q for %s", tc.icon, tc.level)
		}
	}
}

func TestANSIBoldsTheModuleTag(t *testing.T) {
	entry := makeEntry(LevelInfo)
	entry.Location = "a.go:9"
	line := FormatANSI(entry)
	if !strings.Contains(line, "\x1b[1mapi/a.go:9\x1b[0m") {
		t.Errorf("missing bold module tag in %q", line)
	}
}
