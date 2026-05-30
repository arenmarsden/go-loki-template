package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.statusCode = status
	rw.ResponseWriter.WriteHeader(status)
}

// errorRoute writes a purposeful error response
func errorRoute(w http.ResponseWriter, r *http.Request) {
	slog.Error("this is a purposeful error response")
	http.Error(w, "this is a purposeful error message", http.StatusBadRequest)
}

// successRoute is returns a successful response
func successRoute(w http.ResponseWriter, r *http.Request) {
	slog.Info("this is a success message")
	w.WriteHeader(http.StatusOK)
}

// slog middleware to handle logging in normal http.Server
func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		wrapper := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapper, r)

		slog.Info("request",
			"method", r.Method,
			"route", r.URL.Path,
			"status", wrapper.statusCode,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	router := http.NewServeMux()

	router.HandleFunc("GET /error", errorRoute)
	router.HandleFunc("GET /success", successRoute)

	if err := http.ListenAndServe(":8081", logMiddleware(router)); err != nil {
		slog.Error("failed to start server")
		os.Exit(1)
	}
}
