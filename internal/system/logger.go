package system

import (
	"log"
	"os"
	"path/filepath"
)

var debugLogger *log.Logger

// InitDebugLog sets up debug logging to ~/.config/luminux/debug.log.
// Call with enabled=false to disable logging (noop logger).
func InitDebugLog(enabled bool) {
	if !enabled {
		debugLogger = log.New(os.Stderr, "", 0) // will be discarded
		debugLogger.SetOutput(nil)
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	logPath := filepath.Join(home, ".config", "luminux", "debug.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	debugLogger = log.New(f, "[luminux] ", log.LstdFlags)
}

// DebugLog writes a debug message if debug mode is enabled.
func DebugLog(format string, args ...any) {
	if debugLogger != nil && debugLogger.Writer() != nil {
		debugLogger.Printf(format, args...)
	}
}
