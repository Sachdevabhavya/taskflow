// backend/internal/middleware/logger.go
package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

// RequestLogger wraps an http.Handler and logs the request details using slog
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Pass the request to the actual route handler
		next.ServeHTTP(w, r)

		// Log the result after the handler finishes
		slog.Info("HTTP Request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("duration", time.Since(start).String()),
		)
	})
}