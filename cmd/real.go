package cmd

// real.go: the default run path — the GTK UI on the real WhatsApp backend.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	waLog "go.mau.fi/whatsmeow/util/log"

	"github.com/evertonbazu/whats4/internal/backend"
	"github.com/evertonbazu/whats4/internal/fileopen"
	"github.com/evertonbazu/whats4/internal/logredact"
	"github.com/evertonbazu/whats4/internal/misc"
	"github.com/evertonbazu/whats4/internal/model"
	"github.com/evertonbazu/whats4/internal/settings"
	gtkui "github.com/evertonbazu/whats4/internal/ui/gtk"
	"github.com/evertonbazu/whats4/internal/wake"
)

// dataDirs are the config and cache directories of the real backend.
type dataDirs struct{ config, cache string }

// defaultDataDirs: %APPDATA% for settings and %LOCALAPPDATA% for cache.
func defaultDataDirs() (dataDirs, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return dataDirs{}, fmt.Errorf("locate cache dir: %w", err)
	}
	return dataDirs{config: misc.ConfigDir, cache: filepath.Join(cache, misc.APP_NAME)}, nil
}

// Seams for tests: the GTK runner and the backend constructor.
var (
	runGTK          = gtkui.RunOpen
	newBackend      = func(opts backend.Options) (model.Backend, error) { return backend.New(opts) }
	loadAppSettings = settings.LoadSettings
)

// runReal runs the GTK UI on the real backend and returns the exit code.
// The backend is opened only by the primary instance (a second launch just
// presents the running window).
func runReal(cfg gtkConfig, dirs dataDirs, log waLog.Logger) int {
	cfg.opts.Unique = true
	// GApplication normally delegates to the session bus. Desktop ports
	// without D-Bus must still keep two processes out of one account.
	var lock *os.File
	var b model.Backend
	code := runGTK(func() (model.Backend, error) {
		var err error
		if err := misc.EnsurePrivateDir(dirs.config); err != nil {
			return nil, err
		}
		lock, err = fileopen.Lock(filepath.Join(dirs.config, "instance.lock"))
		if err != nil {
			return nil, fmt.Errorf("cannot lock account directory (is Whats4 already running?): %w", err)
		}
		b, err = openReal(dirs, log)
		if err != nil {
			return nil, err
		}
		return b, nil
	}, cfg.opts)
	if b != nil {
		if err := b.Close(); err != nil {
			log.Warnf("close backend: %v", err)
		}
	}
	if lock != nil {
		lock.Close()
	}
	return code
}

// openReal loads the settings and opens the backend.
func openReal(dirs dataDirs, log waLog.Logger) (model.Backend, error) {
	if err := loadAppSettings(); err != nil {
		return nil, fmt.Errorf("load app settings: %w", err)
	}
	b, err := newBackend(backend.Options{ConfigDir: dirs.config, CacheDir: dirs.cache, Log: log, Wake: wake.Watch})
	if err != nil {
		return nil, fmt.Errorf("open backend: %w", err)
	}
	return b, nil
}

// Log levels of settings.GetLogLevel, lowest first.
var logLevels = map[string]int{"DEBUG": 0, "INFO": 1, "WARN": 2, "ERROR": 3}

// textLogger is a waLog.Logger writing "15:04:05.000 [Module LEVEL] msg"
// lines (whatsmeow's Stdout format, without color) to w, usually stderr.
type textLogger struct {
	mu     *sync.Mutex
	w      io.Writer
	module string
	min    int
	now    func() time.Time
}

// newTextLogger logs at level ("DEBUG", "INFO", "WARN", "ERROR"; anything
// else means INFO) and above, without WhatsApp IDs (package logredact).
func newTextLogger(w io.Writer, module, level string) waLog.Logger {
	min, ok := logLevels[strings.ToUpper(level)]
	if !ok {
		min = logLevels["INFO"]
	}
	return &textLogger{mu: &sync.Mutex{}, w: logredact.NewWriter(w), module: module, min: min, now: time.Now}
}

func (l *textLogger) outputf(level, msg string, args ...any) {
	if logLevels[level] < l.min {
		return
	}
	line := fmt.Sprintf("%s [%s %s] %s\n", l.now().Format("15:04:05.000"), l.module, level, fmt.Sprintf(msg, args...))
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = io.WriteString(l.w, line)
}

func (l *textLogger) Errorf(msg string, args ...any) { l.outputf("ERROR", msg, args...) }
func (l *textLogger) Warnf(msg string, args ...any)  { l.outputf("WARN", msg, args...) }
func (l *textLogger) Infof(msg string, args ...any)  { l.outputf("INFO", msg, args...) }
func (l *textLogger) Debugf(msg string, args ...any) { l.outputf("DEBUG", msg, args...) }

func (l *textLogger) Sub(module string) waLog.Logger {
	return &textLogger{mu: l.mu, w: l.w, module: l.module + "/" + module, min: l.min, now: l.now}
}
