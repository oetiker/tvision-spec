package tvision

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// DebugMode enables debug logging
var DebugMode = os.Getenv("TVISION_DEBUG") == "1"

// LogDebug logs debug messages if DebugMode is enabled
func LogDebug(format string, args ...interface{}) {
	if DebugMode {
		msg := fmt.Sprintf(format, args...)
		
		// Get current time with millisecond precision
		now := time.Now()
		timestamp := now.Format("15:04:05.000")
		
		// Get caller information
		_, file, line, ok := runtime.Caller(1)
		if ok {
			// Get just the filename without the full path
			file = filepath.Base(file)
			// Get function name
			pc, _, _, _ := runtime.Caller(1)
			fn := runtime.FuncForPC(pc)
			funcName := ""
			if fn != nil {
				funcName = filepath.Base(fn.Name())
			}
			
			// Write to stderr so it doesn't interfere with the TUI
			fmt.Fprintf(os.Stderr, "[DEBUG] %s %s:%d %s: %s\n", timestamp, file, line, funcName, msg)
		} else {
			// Fallback if we can't get caller info
			fmt.Fprintf(os.Stderr, "[DEBUG] %s %s\n", timestamp, msg)
		}
	}
}