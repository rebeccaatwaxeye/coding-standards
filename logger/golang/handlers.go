package logger

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"
	"time"
)

// Test hooks — swapped by the package's own tests, never by callers.
var (
	exitProcess = os.Exit
	flushDelay  = 200 * time.Millisecond
)

// Recover is the §14.8 fail-loud handler for Go processes: defer it at the
// top of main and of every long-lived goroutine. On panic it logs CRITICAL
// with the panic value and stack, gives sinks a moment to flush, then exits
// non-zero. A process that cannot honour its invariants should die loudly
// and be restarted by the supervisor — not limp along in an unknown state.
//
//	defer log.Recover()
func (l *Logger) Recover() {
	r := recover()
	if r == nil {
		return
	}
	if shouldLog(LevelCritical, resolveLevel(l.explicit)) {
		entry := l.buildEntry(
			LevelCritical,
			"Uncaught panic — process cannot continue",
			&Meta{Data: map[string]any{"type": "panic"}},
			callerLocation(),
		)
		entry.Error = &Error{
			Name:    "Panic",
			Message: fmt.Sprintf("%v", r),
			Stack:   strings.TrimRight(string(debug.Stack()), "\n"),
		}
		l.dispatch(entry)
	}
	time.Sleep(flushDelay)
	exitProcess(1)
}
