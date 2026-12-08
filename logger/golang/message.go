package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
)

// NormaliseError converts any error into structured {Name, Message, Stack,
// Code} data — the stack is preserved, never lost to a flattened string
// (§14.3). The name comes from the concrete type (package qualifier
// stripped), the message from Error(), and the stack is the goroutine stack
// captured at the call site. If the error chain implements
// interface{ ErrorCode() string }, its code fills Code.
func NormaliseError(err error) *Error {
	if err == nil {
		return nil
	}
	out := &Error{
		Name:    errorTypeName(err),
		Message: err.Error(),
		Stack:   strings.TrimRight(string(debug.Stack()), "\n"),
	}
	var coder interface{ ErrorCode() string }
	if errors.As(err, &coder) {
		out.Code = coder.ErrorCode()
	}
	return out
}

// errorTypeName extracts the concrete type name without package qualifier:
// "*fs.PathError" → "PathError", "*errors.errorString" → "errorString".
// Mirrors the Rust port's rsplit("::") on type_name.
func errorTypeName(err error) string {
	full := fmt.Sprintf("%T", err)
	full = strings.TrimPrefix(full, "*")
	if idx := strings.LastIndex(full, "."); idx >= 0 {
		return full[idx+1:]
	}
	return full
}

// normalizeData converts arbitrary caller data into JSON-shaped values
// (map[string]any, []any, string, json.Number, bool, nil) so redaction and
// the JSON formatter see a uniform structure — the same shape the Rust port
// gets from serde_json::Value. Values that cannot be marshalled fall back to
// their %v rendering — the logger never throws.
func normalizeData(data any) any {
	if data == nil {
		return nil
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return fmt.Sprintf("%v", data)
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	var out any
	if err := decoder.Decode(&out); err != nil {
		return fmt.Sprintf("%v", data)
	}
	return out
}
