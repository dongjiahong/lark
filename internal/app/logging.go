package app

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
)

const maxLogBytes = 2 << 20 // 2 MiB

func logDir() string {
	if runtime.GOOS == "darwin" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, "Library", "Logs", "Lark")
		}
	}
	if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		return filepath.Join(cfg, "Lark", "logs")
	}
	return filepath.Join(os.TempDir(), "lark-logs")
}

func rotateIfLarge(path string) {
	info, err := os.Stat(path)
	if err != nil || info.Size() < maxLogBytes {
		return
	}
	_ = os.Rename(path, path+".1")
}

// initLogging configures persistent application logging and Go runtime crash
// output (panics / fatal throws) so unexpected exits from Finder/Dock launches
// always leave a stack trace on disk.
func initLogging() func() {
	dir := logDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return func() {}
	}

	crashPath := filepath.Join(dir, "crash.log")
	rotateIfLarge(crashPath)
	if cf, err := os.OpenFile(crashPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
		_ = debug.SetCrashOutput(cf, debug.CrashOptions{})
		_ = cf.Close()
	}

	appLogPath := filepath.Join(dir, "lark.log")
	rotateIfLarge(appLogPath)
	lf, err := os.OpenFile(appLogPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return func() {}
	}
	log.SetOutput(io.MultiWriter(os.Stderr, lf))
	log.SetFlags(log.LstdFlags | log.Lmicroseconds | log.Lshortfile)
	log.Printf("lark: starting (pid=%d, go=%s)", os.Getpid(), runtime.Version())
	return func() {
		log.Printf("lark: exiting (pid=%d)", os.Getpid())
		_ = lf.Close()
	}
}
