package logger

import "testing"

func TestResolveLevelEnvMatrix(t *testing.T) {
	clear := func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "")
		t.Setenv("NODE_ENV", "")
		t.Setenv("DEV", "")
	}

	t.Run("production default is ERROR", func(t *testing.T) {
		clear(t)
		if got := resolveLevel(nil); got != LevelError {
			t.Errorf("got %s", got)
		}
	})

	t.Run("dev signals drop to DEBUG", func(t *testing.T) {
		clear(t)
		t.Setenv("NODE_ENV", "development")
		if got := resolveLevel(nil); got != LevelDebug {
			t.Errorf("NODE_ENV=development: got %s", got)
		}
		t.Setenv("NODE_ENV", "")
		t.Setenv("DEV", "true")
		if got := resolveLevel(nil); got != LevelDebug {
			t.Errorf("DEV=true: got %s", got)
		}
	})

	t.Run("test is SILENT", func(t *testing.T) {
		clear(t)
		t.Setenv("NODE_ENV", "test")
		if got := resolveLevel(nil); got != LevelSilent {
			t.Errorf("got %s", got)
		}
	})

	t.Run("LOG_LEVEL overrides detection case-insensitively", func(t *testing.T) {
		clear(t)
		t.Setenv("NODE_ENV", "test")
		t.Setenv("LOG_LEVEL", "warn")
		if got := resolveLevel(nil); got != LevelWarn {
			t.Errorf("got %s", got)
		}
	})

	t.Run("invalid LOG_LEVEL is ignored", func(t *testing.T) {
		clear(t)
		t.Setenv("LOG_LEVEL", "garbage")
		if got := resolveLevel(nil); got != LevelError {
			t.Errorf("got %s", got)
		}
	})

	t.Run("explicit beats everything", func(t *testing.T) {
		clear(t)
		t.Setenv("LOG_LEVEL", "warn")
		explicit := LevelInfo
		if got := resolveLevel(&explicit); got != LevelInfo {
			t.Errorf("got %s", got)
		}
	})
}

func TestShouldLogSemantics(t *testing.T) {
	cases := []struct {
		entry, minimum Level
		want           bool
	}{
		// SILENT is a disable switch, not a point on the severity scale.
		{LevelInfo, LevelSilent, false},
		{LevelSilent, LevelDebug, false},
		{LevelDebug, LevelError, false},
		{LevelError, LevelError, true},
		{LevelCritical, LevelError, true},
		{LevelDebug, LevelDebug, true},
	}
	for _, tc := range cases {
		if got := shouldLog(tc.entry, tc.minimum); got != tc.want {
			t.Errorf("shouldLog(%s, %s) = %v, want %v", tc.entry, tc.minimum, got, tc.want)
		}
	}
}

func TestParseLevel(t *testing.T) {
	if level, ok := ParseLevel("critical"); !ok || level != LevelCritical {
		t.Errorf("critical → %v, %v", level, ok)
	}
	if _, ok := ParseLevel("nope"); ok {
		t.Error("nope should not parse")
	}
}
