package logger

import (
	"reflect"
	"regexp"
	"testing"
)

func defaultTestPatterns() []*regexp.Regexp { return buildPatterns(nil, true) }

func TestBuildPatternsDefaultsIncludePassword(t *testing.T) {
	patterns := buildPatterns(nil, true)
	if len(patterns) == 0 {
		t.Fatal("no patterns")
	}
	if !keyIsSensitive("password", patterns) {
		t.Error("password not sensitive")
	}
}

func TestBuildPatternsAppendsCustomCaseInsensitively(t *testing.T) {
	patterns := buildPatterns([]string{"internal_id"}, true)
	if !keyIsSensitive("INTERNAL_ID", patterns) {
		t.Error("INTERNAL_ID not sensitive")
	}
}

func TestBuildPatternsCanOmitDefaults(t *testing.T) {
	patterns := buildPatterns([]string{"custom"}, false)
	if !keyIsSensitive("custom", patterns) {
		t.Error("custom not sensitive")
	}
	if keyIsSensitive("password", patterns) {
		t.Error("password should not be sensitive without defaults")
	}
}

func TestBuildPatternsIgnoresInvalidRegex(t *testing.T) {
	patterns := buildPatterns([]string{"([invalid"}, true)
	if !keyIsSensitive("password", patterns) {
		t.Error("defaults must survive an invalid additional pattern")
	}
}

func TestRedactsKnownSensitiveKeys(t *testing.T) {
	in := map[string]any{"password": "hunter2", "user": "alice"}
	want := map[string]any{"password": "[REDACTED]", "user": "alice"}
	if got := redactValue(in, defaultTestPatterns()); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestRedactsKeysCaseInsensitively(t *testing.T) {
	in := map[string]any{"API_KEY": "abc", "ApiKey": "def", "apikey": "ghi"}
	want := map[string]any{"API_KEY": "[REDACTED]", "ApiKey": "[REDACTED]", "apikey": "[REDACTED]"}
	if got := redactValue(in, defaultTestPatterns()); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestRedactsNestedObjectsRecursively(t *testing.T) {
	in := map[string]any{
		"request": map[string]any{
			"headers": map[string]any{
				"authorization": "Bearer xyz",
				"content-type":  "application/json",
			},
		},
	}
	want := map[string]any{
		"request": map[string]any{
			"headers": map[string]any{
				"authorization": "[REDACTED]",
				"content-type":  "application/json",
			},
		},
	}
	if got := redactValue(in, defaultTestPatterns()); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestRedactsInsideArrays(t *testing.T) {
	in := map[string]any{"users": []any{map[string]any{"token": "a"}, map[string]any{"token": "b"}}}
	want := map[string]any{"users": []any{map[string]any{"token": "[REDACTED]"}, map[string]any{"token": "[REDACTED]"}}}
	if got := redactValue(in, defaultTestPatterns()); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestPreservesNonSensitiveData(t *testing.T) {
	in := map[string]any{"orderId": 42, "status": "ok", "nested": map[string]any{"a": 1}}
	if got := redactValue(in, defaultTestPatterns()); !reflect.DeepEqual(got, in) {
		t.Errorf("got %v", got)
	}
}

func TestPassesPrimitivesThrough(t *testing.T) {
	for _, v := range []any{"plain string", 42, true, nil} {
		if got := redactValue(v, defaultTestPatterns()); !reflect.DeepEqual(got, v) {
			t.Errorf("redactValue(%v) = %v", v, got)
		}
	}
}

func TestRedactDataNilAndEmptyPatterns(t *testing.T) {
	if got := redactData(nil, defaultTestPatterns()); got != nil {
		t.Errorf("nil data → %v", got)
	}
	in := map[string]any{"password": "x"}
	if got := redactData(in, nil); !reflect.DeepEqual(got, in) {
		t.Errorf("no patterns must pass data through, got %v", got)
	}
}
