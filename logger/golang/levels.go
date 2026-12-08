package logger

import "os"

// resolveLevel resolves the effective log level from explicit param → env
// var → environment detection (§14.2):
//  1. Explicit Level in Options
//  2. LOG_LEVEL env var (case-insensitive, invalid values ignored)
//  3. Environment detection: dev → DEBUG, prod → ERROR, test → SILENT
func resolveLevel(explicit *Level) Level {
	if explicit != nil {
		return *explicit
	}
	if level, ok := envLevel(); ok {
		return level
	}
	if isTest() {
		return LevelSilent
	}
	if isDev() {
		return LevelDebug
	}
	return LevelError
}

// shouldLog reports whether entry should be emitted given minimum.
//
// SILENT is a disable switch, not a point on the severity scale — it
// suppresses everything regardless of numeric ordering. (Its value of 0
// would otherwise let every entry through a >= comparison, which is the
// opposite of the intent.)
func shouldLog(entry, minimum Level) bool {
	if minimum == LevelSilent || entry == LevelSilent {
		return false
	}
	return entry >= minimum
}

func envVar(key string) string {
	return os.Getenv(key)
}

func envLevel() (Level, bool) {
	raw := envVar("LOG_LEVEL")
	if raw == "" {
		return 0, false
	}
	return ParseLevel(raw)
}

func isDev() bool {
	return envVar("NODE_ENV") == "development" || envVar("DEV") == "true"
}

func isTest() bool {
	return envVar("NODE_ENV") == "test"
}
