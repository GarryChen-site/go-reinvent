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

	r := reHttp.New()

	r.GET("/index", func(c *reHttp.Context) {
		c.HTML(http.StatusOK, "<h1>Index Page</h1>")
	})

	v1 := r.Group("/v1")
	{
		v1.GET("/", func(c *reHttp.Context) {
			c.HTML(http.StatusOK, "<h1>V1 Hello</h1>")
		})

		r.GET("/hello", func(c *reHttp.Context) {
			// http://localhost:9999/hello?name=tom
			c.String(http.StatusOK, "hello %s, you're at %s\n", c.Query("name"), c.Path)
		})
	}

	v2 := r.Group("/v2")
	v2.Use(onlyForV2())
	{
		v2.GET("/hello/:name", func(c *reHttp.Context) {
			// http://localhost:9999/hello/tom
			c.String(http.StatusOK, "hello %s, you're at %s\n", c.Param("name"), c.Path)
		})

		v2.POST("/login", func(c *reHttp.Context) {
			c.JSON(http.StatusOK, reHttp.H{
				"username": c.PostForm("username"),
				"password": c.PostForm("password"),
			})
		})
	}

	if err := r.Run(":9999"); err != nil {
		slog.Error("Server error", "error", err)
	}

}
