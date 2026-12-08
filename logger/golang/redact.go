package logger

import "regexp"

// Mandatory redaction — runs before every sink, always on, cannot be
// disabled (§14.6).
//
// Default patterns (case-insensitive, applied recursively to meta data)
// mirror @nocturna/logger exactly: token, password, passwd, pwd, secret,
// credential, authorization, bearer, api[_-]?key, apikey, access[_-]?key,
// private[_-]?key, cookie, session, jwt, otp.
//
// Redacted values become "[REDACTED]" — never truncated-but-partial.
// Redaction is by KEY: plain string values are never redacted directly.

var defaultPatterns = []string{
	`token`,
	`password`,
	`passwd`,
	`pwd`,
	`secret`,
	`credential`,
	`authorization`,
	`bearer`,
	`api[_-]?key`,
	`apikey`,
	`access[_-]?key`,
	`private[_-]?key`,
	`cookie`,
	`session`,
	`jwt`,
	`otp`,
}

// buildPatterns combines the defaults with user overrides. Additional
// patterns are case-insensitive; ones that fail to compile are ignored —
// the logger never throws.
func buildPatterns(additional []string, includeDefaults bool) []*regexp.Regexp {
	var patterns []*regexp.Regexp
	if includeDefaults {
		for _, p := range defaultPatterns {
			patterns = append(patterns, regexp.MustCompile(`(?i)`+p))
		}
	}
	for _, p := range additional {
		if re, err := regexp.Compile(`(?i)` + p); err == nil {
			patterns = append(patterns, re)
		}
	}
	return patterns
}

func keyIsSensitive(key string, patterns []*regexp.Regexp) bool {
	for _, p := range patterns {
		if p.MatchString(key) {
			return true
		}
	}
	return false
}

// redactValue deep-redacts a JSON-normalised value. Object keys matching a
// pattern get their value replaced with "[REDACTED]"; nested objects and
// arrays are traversed recursively. Strings are never redacted directly —
// only by key.
func redactValue(value any, patterns []*regexp.Regexp) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, val := range v {
			if keyIsSensitive(key, patterns) {
				out[key] = "[REDACTED]"
			} else {
				out[key] = redactValue(val, patterns)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = redactValue(item, patterns)
		}
		return out
	default:
		// strings, numbers, booleans, nil — pass through
		return value
	}
}

// redactData redacts an entry's data field. The error field needs no
// redaction: it is a fixed {Name, Message, Stack, Code} struct with no
// free-form keys. Returns a new value; the input is not mutated.
func redactData(data any, patterns []*regexp.Regexp) any {
	if data == nil || len(patterns) == 0 {
		return data
	}
	return redactValue(data, patterns)
}
