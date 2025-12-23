package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mux := http.NewServeMux()

	// Go 1.22+: Method-based routing patterns
	mux.HandleFunc("GET /", indexHandler)
	mux.HandleFunc("GET /hello", helloHandler)

	server := &http.Server{
		Addr:         ":9999",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		slog.Info("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			slog.Error("Server shutdown failed", "error", err)
		}
	}()

	slog.Info("Server starting", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
	slog.Info("Server stopped")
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
