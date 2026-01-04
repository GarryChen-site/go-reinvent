package main

import (
	"log/slog"
	"net/http"
	"reHttp"
	"time"
)

func onlyForV2() reHttp.HandlerFunc {
	return func(c *reHttp.Context) {
		t := time.Now()
		c.Fail(http.StatusInternalServerError, "Internal Server Error")
		slog.Info("request completed", "statusCode", c.StatusCode, "uri", c.Req.RequestURI, "duration", time.Since(t), "group", "/v2")
	}
}

func main() {

	r := reHttp.Default()

	r.GET("/", func(c *reHttp.Context) {
		c.String(http.StatusOK, "Hello reHttp\n")
	})
	// index out of range for testing Recovery()
	r.GET("/panic", func(c *reHttp.Context) {
		names := []string{"reHttp"}
		c.String(http.StatusOK, names[100])
	})

	if err := r.Run(":9999"); err != nil {
		slog.Error("Server error", "error", err)
	}

}
