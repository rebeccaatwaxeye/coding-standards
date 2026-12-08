package logger

// Level is the numeric severity — higher value = more severe.
// Spaced by 10 so new levels can be inserted without renumbering.
type Level int

const (
	LevelSilent   Level = 0
	LevelDebug    Level = 10
	LevelInfo     Level = 20
	LevelWarn     Level = 30
	LevelError    Level = 40
	LevelCritical Level = 50
)

// String returns the canonical upper-case name ("DEBUG", "INFO", ...).
func (l Level) String() string {
	switch l {
	case LevelSilent:
		return "SILENT"
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	case LevelCritical:
		return "CRITICAL"
	default:
		return ""
	}
}

// ParseLevel parses a level name case-insensitively, mirroring LOG_LEVEL
// handling. The second return is false for unrecognised input.
func ParseLevel(raw string) (Level, bool) {
	switch upperASCII(raw) {
	case "SILENT":
		return LevelSilent, true
	case "DEBUG":
		return LevelDebug, true
	case "INFO":
		return LevelInfo, true
	case "WARN":
		return LevelWarn, true
	case "ERROR":
		return LevelError, true
	case "CRITICAL":
		return LevelCritical, true
	default:
		return 0, false
	}
}

func upperASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - ('a' - 'A')
		}
	}
	return string(b)
}

// Entry is the structured log entry — the canonical type passed to every
// sink. Never format this yourself; sinks handle formatting. Optional string
// fields use the empty string as "absent".
type Entry struct {
	Timestamp string
	Level     Level
	Module    string
	Message   string
	// Location is the caller "file:line" (basename only); empty when unavailable.
	Location string
	// TraceID correlates related operations across services.
	TraceID string
	// Operation is the operation name (e.g. "startScan", "getPages").
	Operation string
	// Data is the structured payload, JSON-normalised at entry build time and
	// redacted before it reaches a sink.
	Data any
	// Error carries {Name, Message, Stack, Code} — never a flattened string.
	Error *Error
}

// Error is an error as structured data — the stack is preserved, never lost.
// Empty Stack/Code mean "absent".
type Error struct {
	Name    string
	Message string
	Stack   string
	Code    string
}

// Meta is the metadata accepted by the *With logger methods. Level, module,
// timestamp, and location are injected automatically; callers provide only
// what varies per call.
type Meta struct {
	TraceID   string
	Operation string
	// Data is the structured payload. It is JSON-normalised at entry build
	// time (structs become maps, []byte encodes as base64 per encoding/json)
	// and redacted before it reaches a sink.
	Data any
	// Err is normalised into Entry.Error: name from the concrete type,
	// message from Error(), stack captured at the call site. An error whose
	// chain implements interface{ ErrorCode() string } also fills Code.
	Err error
}

// Sink is the output backend interface. The logger calls Write for every
// entry that passes the level filter. A sink must never panic; a panicking
// sink is reported to stderr and permanently disabled (§14.3).
//
// A sink may additionally implement interface{ Dispose() }; it is called by
// Logger.Dispose so sinks holding resources can clean up.
type Sink interface {
	Write(Entry)
}

// Options configures NewLogger.
type Options struct {
	// Module is bound once at creation — not repeated per call.
	Module string
	// Level is the minimum level to emit. nil resolves via the LOG_LEVEL env
	// var (case-insensitive), then environment detection: DEBUG in
	// development, SILENT in tests, ERROR in production (§14.2).
	Level *Level
	// Sinks to write to. nil means [ConsoleSink()].
	Sinks []Sink
	// RedactAdditionalPatterns are extra case-insensitive key patterns
	// (regex syntax) to redact beyond the built-in list. Invalid patterns
	// are ignored.
	RedactAdditionalPatterns []string
	// DisableDefaultRedaction turns off the built-in patterns.
	// NOT RECOMMENDED — redaction is mandatory (§14.6).
	DisableDefaultRedaction bool
}
