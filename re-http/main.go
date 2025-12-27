package main

import (
	"log/slog"
	"net/http"
	"reHttp"
)

func main() {

	r := reHttp.New()

	r.GET("/", func(c *reHttp.Context) {
		c.HTML(http.StatusOK, "<h1>Hello ReHttp</h1>")
	})

	r.GET("/hello", func(c *reHttp.Context) {
		// http://localhost:9999/hello?name=tom
		c.String(http.StatusOK, "hello %s, you're at %s\n", c.Query("name"), c.Path)
	})

	r.GET("/hello/:name", func(c *reHttp.Context) {
		// http://localhost:9999/hello/tom
		c.String(http.StatusOK, "hello %s, you're at %s\n", c.Param("name"), c.Path)
	})

	r.GET("/assets/*filepath", func(c *reHttp.Context) {
		// http://localhost:9999/assets/css/test.css
		c.String(http.StatusOK, "filepath = %s\n", c.Param("filepath"))
	})

	if err := r.Run(":9999"); err != nil {
		slog.Error("Server error", "error", err)
	}

}
