package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"reHttp"
)

func main() {

	r := reHttp.New()

	r.GET("/", indexHandler)
	r.GET("/hello", helloHandler)

	if err := r.Run(":9999"); err != nil {
		slog.Error("Server error", "error", err)
	}

}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if _, err := fmt.Fprintf(w, "Welcome to the index page! URL Path: %s", r.URL.Path); err != nil {
		slog.Error("Error writing response", "error", err)
	}
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	for k, v := range r.Header {
		if _, err := fmt.Fprintf(w, "Header[%q] = %q\n", k, v); err != nil {
			slog.Error("Error writing response", "error", err)
			return
		}
	}
}
