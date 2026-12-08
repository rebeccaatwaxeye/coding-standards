package logger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var fileSinkNow = time.Date(2026, 2, 1, 14, 0, 0, 0, time.Local)

func newTestFileSink(t *testing.T, opts FileSinkOptions) *fileSink {
	t.Helper()
	sink := FileSink(opts).(*fileSink)
	sink.now = func() time.Time { return fileSinkNow }
	return sink
}

func writeAgedFile(t *testing.T, dir, name string, size int, age time.Duration) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
	mtime := fileSinkNow.Add(-age)
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

func TestFileSinkWritesDailyPlainTextFile(t *testing.T) {
	dir := t.TempDir()
	sink := newTestFileSink(t, FileSinkOptions{Dir: dir})

	entry := makeEntry(LevelInfo)
	sink.Write(entry)

	content, err := os.ReadFile(filepath.Join(dir, "app-2026-02-01.log"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != FormatPlainText(entry) {
		t.Errorf("got %q, want %q", content, FormatPlainText(entry))
	}
}

func TestFileSinkRotatesOnDateChange(t *testing.T) {
	dir := t.TempDir()
	sink := newTestFileSink(t, FileSinkOptions{Dir: dir})

	sink.Write(makeEntry(LevelInfo))
	day := fileSinkNow
	sink.now = func() time.Time { return day.Add(24 * time.Hour) }
	sink.Write(makeEntry(LevelInfo))

	for _, name := range []string{"app-2026-02-01.log", "app-2026-02-02.log"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("missing %s", name)
		}
	}
}

func TestFileSinkPrunesFilesOlderThanRetention(t *testing.T) {
	dir := t.TempDir()
	writeAgedFile(t, dir, "app-2026-01-10.log", 10, 20*24*time.Hour)
	writeAgedFile(t, dir, "app-2026-01-30.log", 10, 2*24*time.Hour)
	writeAgedFile(t, dir, "unrelated.txt", 10, 90*24*time.Hour)

	sink := newTestFileSink(t, FileSinkOptions{Dir: dir}) // default 14 days
	sink.Write(makeEntry(LevelInfo))

	if _, err := os.Stat(filepath.Join(dir, "app-2026-01-10.log")); !os.IsNotExist(err) {
		t.Error("20-day-old file must be pruned")
	}
	if _, err := os.Stat(filepath.Join(dir, "app-2026-01-30.log")); err != nil {
		t.Error("2-day-old file must be kept")
	}
	if _, err := os.Stat(filepath.Join(dir, "unrelated.txt")); err != nil {
		t.Error("non-log files must never be pruned")
	}
}

func TestFileSinkPrunesOldestFirstOverSizeCap(t *testing.T) {
	dir := t.TempDir()
	writeAgedFile(t, dir, "app-2026-01-29.log", 400*1024, 3*24*time.Hour)
	writeAgedFile(t, dir, "app-2026-01-30.log", 400*1024, 2*24*time.Hour)
	writeAgedFile(t, dir, "app-2026-01-31.log", 400*1024, 24*time.Hour)

	sink := newTestFileSink(t, FileSinkOptions{Dir: dir, MaxTotalSizeMB: 1})
	sink.Write(makeEntry(LevelInfo))

	if _, err := os.Stat(filepath.Join(dir, "app-2026-01-29.log")); !os.IsNotExist(err) {
		t.Error("oldest file must be pruned first when over the size cap")
	}
	if _, err := os.Stat(filepath.Join(dir, "app-2026-01-31.log")); err != nil {
		t.Error("newer files must be kept once under the cap")
	}
}

func TestFileSinkNegativeValuesDisablePruning(t *testing.T) {
	dir := t.TempDir()
	writeAgedFile(t, dir, "app-2020-01-01.log", 10, 365*24*time.Hour)

	sink := newTestFileSink(t, FileSinkOptions{Dir: dir, RetainDays: -1, MaxTotalSizeMB: -1})
	sink.Write(makeEntry(LevelInfo))

	if _, err := os.Stat(filepath.Join(dir, "app-2020-01-01.log")); err != nil {
		t.Error("pruning disabled — old file must be kept")
	}
}

func TestFileSinkDefaults(t *testing.T) {
	sink := FileSink(FileSinkOptions{}).(*fileSink)
	if sink.dir != "./logs" || sink.retainDays != 14 || sink.maxTotalSizeMB != 100 {
		t.Errorf("defaults = %q, %d, %d", sink.dir, sink.retainDays, sink.maxTotalSizeMB)
	}
}

func TestFileSinkWriteFailureDoesNotPanic(t *testing.T) {
	// A regular file where the directory should be makes MkdirAll fail.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	sink := newTestFileSink(t, FileSinkOptions{Dir: blocker})
	sink.Write(makeEntry(LevelInfo)) // must not panic; reports to stderr
}

func TestFileSinkPrunesOnlyOncePerDay(t *testing.T) {
	dir := t.TempDir()
	sink := newTestFileSink(t, FileSinkOptions{Dir: dir})

	sink.Write(makeEntry(LevelInfo))
	writeAgedFile(t, dir, "app-2026-01-01.log", 10, 60*24*time.Hour)
	sink.Write(makeEntry(LevelInfo)) // same day — no second prune

	if _, err := os.Stat(filepath.Join(dir, "app-2026-01-01.log")); err != nil {
		t.Error("prune must run on the first write of each day only")
	}
	if !strings.HasSuffix(sink.currentPath, "app-2026-02-01.log") {
		t.Errorf("currentPath = %q", sink.currentPath)
	}
}
