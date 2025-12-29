package reHttp

import (
	"log/slog"
	"time"
)

func Logger() HandlerFunc {
	return func(c *Context) {
		t := time.Now()
		// Process request
		c.Next()
		// Calculate resolution time
		logLatency := time.Since(t)
		method := c.Method
		statusCode := c.StatusCode
		path := c.Path

		slog.Info("Request info",
			"status", statusCode,
			"method", method,
			"path", path,
			"latency", logLatency,
		)
	}
}
