package reHttp

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"strings"
)

// trace generates a detailed stack trace for debugging panics.
// Uses runtime.CallersFrames (recommended approach since Go 1.7) for accurate frame information.
func trace(msg string) string {
	var pcs [32]uintptr
	n := runtime.Callers(3, pcs[:])

	var str strings.Builder
	str.Grow(len(msg) + n*128) // Pre-allocate approximate size
	str.WriteString(msg)
	str.WriteString("\nTraceback:")

	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()
		str.WriteString(fmt.Sprintf("\n\t%s:%d %s", frame.File, frame.Line, frame.Function))
		if !more {
			break
		}
	}
	return str.String()
}

func Recovery() HandlerFunc {
	return func(c *Context) {
		defer func() {
			if err := recover(); err != nil {
				message := fmt.Sprintf("%s", err)
				// Use Error level for panics, with structured logging
				slog.Error("panic recovered",
					"error", message,
					"path", c.Path,
					"method", c.Method)
				// Print stack trace to stderr to preserve newlines (like Java)
				fmt.Fprintln(os.Stderr, trace(message))
				c.Fail(http.StatusInternalServerError, "Internal Server Error")
			}
		}()
		c.Next()
	}
}
