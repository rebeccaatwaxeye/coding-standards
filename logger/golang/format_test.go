package logger

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Parity fixtures — ../parity-fixtures.json is the canonical source, shared
// by every language's format suite (§14.9). Assertions here are byte-for-byte
// against the file; language-specific extras live at the bottom.

type parityError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

type parityCase struct {
	Name      string         `json:"name"`
	Level     string         `json:"level"`
	Location  string         `json:"location"`
	TraceID   string         `json:"traceId"`
	Operation string         `json:"operation"`
	Data      map[string]any `json:"data"`
	Error     *parityError   `json:"error"`
	Expected  string         `json:"expected"`
}

type parityFixtures struct {
	Base struct {
		Timestamp string `json:"timestamp"`
		Module    string `json:"module"`
		Message   string `json:"message"`
	} `json:"base"`
	PlainText []parityCase `json:"plain_text"`
	JSON      []parityCase `json:"json"`
	ANSI      struct {
		DimTimestamp string `json:"dim_timestamp"`
		Levels       []struct {
			Level string `json:"level"`
			ANSI  string `json:"ansi"`
			Icon  string `json:"icon"`
		} `json:"levels"`
		BoldModuleWithLocation struct {
			Location string `json:"location"`
			Expected string `json:"expected"`
		} `json:"bold_module_with_location"`
	} `json:"ansi"`
}

func loadParityFixtures(t *testing.T) parityFixtures {
	t.Helper()
	raw, err := os.ReadFile("../parity-fixtures.json")
	if err != nil {
		t.Fatalf("load parity fixtures: %v", err)
	}
	var fixtures parityFixtures
	if err := json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatalf("parse parity fixtures: %v", err)
	}
	return fixtures
}

func (f parityFixtures) baseEntry(level Level) Entry {
	return Entry{
		Timestamp: f.Base.Timestamp,
		Level:     level,
		Module:    f.Base.Module,
		Message:   f.Base.Message,
	}
}

func (f parityFixtures) entry(t *testing.T, c parityCase) Entry {
	t.Helper()
	level, ok := ParseLevel(c.Level)
	if !ok {
		t.Fatalf("fixture level %q does not parse", c.Level)
	}
	entry := f.baseEntry(level)
	entry.Location = c.Location
	entry.TraceID = c.TraceID
	entry.Operation = c.Operation
	if c.Data != nil {
		entry.Data = normalizeData(c.Data)
	}
	if c.Error != nil {
		entry.Error = &Error{Name: c.Error.Name, Message: c.Error.Message}
	}
	return entry
}

func TestPlainTextParityFixtures(t *testing.T) {
	fixtures := loadParityFixtures(t)
	for _, c := range fixtures.PlainText {
		t.Run(c.Name, func(t *testing.T) {
			if got := FormatPlainText(fixtures.entry(t, c)); got != c.Expected {
				t.Errorf("got %q, want %q", got, c.Expected)
			}
		})
	}
}

func TestJSONParityFixtures(t *testing.T) {
	fixtures := loadParityFixtures(t)
	for _, c := range fixtures.JSON {
		t.Run(c.Name, func(t *testing.T) {
			if got := FormatJSON(fixtures.entry(t, c)); got != c.Expected {
				t.Errorf("got %q, want %q", got, c.Expected)
			}
		})
	}
}

func TestANSIParityFixtures(t *testing.T) {
	fixtures := loadParityFixtures(t)

	line := FormatANSI(fixtures.baseEntry(LevelInfo))
	if !strings.Contains(line, fixtures.ANSI.DimTimestamp) {
		t.Errorf("missing dim timestamp %q in %q", fixtures.ANSI.DimTimestamp, line)
	}

	for _, lc := range fixtures.ANSI.Levels {
		level, ok := ParseLevel(lc.Level)
		if !ok {
			t.Fatalf("fixture level %q does not parse", lc.Level)
		}
		line := FormatANSI(fixtures.baseEntry(level))
		if !strings.Contains(line, lc.ANSI) {
			t.Errorf("missing colour %q for %s", lc.ANSI, lc.Level)
		}
		if !strings.Contains(line, lc.Icon) {
			t.Errorf("missing icon %q for %s", lc.Icon, lc.Level)
		}
	}

	bold := fixtures.ANSI.BoldModuleWithLocation
	entry := fixtures.baseEntry(LevelInfo)
	entry.Location = bold.Location
	if line := FormatANSI(entry); !strings.Contains(line, bold.Expected) {
		t.Errorf("missing bold tag %q in %q", bold.Expected, line)
	}
}

// ---- Language-specific extras (not part of the shared fixtures) ----

func makeEntry(level Level) Entry {
	return Entry{
		Timestamp: "01-02-2026 14:05:32",
		Level:     level,
		Module:    "api",
		Message:   "server listening",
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
