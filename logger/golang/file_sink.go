package logger

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// FileSinkOptions configures FileSink.
type FileSinkOptions struct {
	// Dir is the log directory. Default "./logs". Provided by the host,
	// never hard-coded (§14.7): servers use the LOG_DIR env var.
	Dir string
	// RetainDays is the retention window. Default 14 (§14.7; desktop hosts
	// pass 7). Negative disables age pruning.
	RetainDays int
	// MaxTotalSizeMB caps the total log directory size; oldest files are
	// pruned first. Default 100. Negative disables the size cap.
	MaxTotalSizeMB int
}

// fileSink writes daily-rotated plain-text logs (§14.7).
//
// File name pattern: app-YYYY-MM-DD.log. Files older than RetainDays are
// pruned on the first write of each day; when the directory exceeds
// MaxTotalSizeMB, oldest files are removed first. Prune failures never
// crash the app.
type fileSink struct {
	dir            string
	retainDays     int
	maxTotalSizeMB int

	now func() time.Time // test hook; time.Now in production

	mu          sync.Mutex
	currentPath string
	currentDate string
	prunedToday bool
}

// FileSink creates the daily-rotated file sink.
func FileSink(opts FileSinkOptions) Sink {
	dir := opts.Dir
	if dir == "" {
		dir = "./logs"
	}
	retainDays := opts.RetainDays
	if retainDays == 0 {
		retainDays = 14
	}
	maxTotalSizeMB := opts.MaxTotalSizeMB
	if maxTotalSizeMB == 0 {
		maxTotalSizeMB = 100
	}
	return &fileSink{
		dir:            dir,
		retainDays:     retainDays,
		maxTotalSizeMB: maxTotalSizeMB,
		now:            time.Now,
	}
}

func (s *fileSink) Write(e Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()

	today := s.now().Format("2006-01-02")
	if today != s.currentDate {
		s.currentDate = today
		s.currentPath = filepath.Join(s.dir, "app-"+today+".log")
		s.prunedToday = false
	}

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		stderrf("[logger/file] write failed: %v", err)
		return
	}
	if err := appendLine(s.currentPath, FormatPlainText(e)); err != nil {
		stderrf("[logger/file] write failed: %v", err)
		return
	}

	if !s.prunedToday {
		s.prunedToday = true
		s.pruneOldFiles()
	}
}

// pruneOldFiles removes log files older than retainDays and, when the
// directory total exceeds maxTotalSizeMB, prunes oldest first. Failures
// skip the affected file — a full disk must not crash the app (§14.7).
func (s *fileSink) pruneOldFiles() {
	if s.retainDays < 0 && s.maxTotalSizeMB < 0 {
		return
	}

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return // directory read failed — skip pruning
	}
	var files []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, "app-") && strings.HasSuffix(name, ".log") {
			files = append(files, name)
		}
	}
	sort.Strings(files) // alphabetical = chronological

	retain := time.Duration(s.retainDays) * 24 * time.Hour
	maxBytes := int64(s.maxTotalSizeMB) * 1024 * 1024

	var totalSize int64
	sizes := make(map[string]int64, len(files))
	for _, name := range files {
		info, err := os.Stat(filepath.Join(s.dir, name))
		if err != nil {
			continue // skip unreadable files
		}
		totalSize += info.Size()
		sizes[name] = info.Size()

		if s.retainDays > 0 && s.now().Sub(info.ModTime()) > retain {
			if os.Remove(filepath.Join(s.dir, name)) == nil {
				totalSize -= info.Size()
			}
		}
	}

	// If over the total size cap, prune oldest first.
	if s.maxTotalSizeMB > 0 {
		for _, name := range files {
			if totalSize <= maxBytes {
				break
			}
			size, ok := sizes[name]
			if !ok {
				continue // already pruned by age or unreadable
			}
			if _, err := os.Stat(filepath.Join(s.dir, name)); err != nil {
				continue // already gone
			}
			if os.Remove(filepath.Join(s.dir, name)) == nil {
				totalSize -= size
			}
		}
	}
}
