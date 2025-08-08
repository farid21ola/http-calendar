package middleware

import (
	"net/http"

	"go.uber.org/zap"
)

// LoggingMiddleware logs method, URL and processing time for every HTTP request
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)

		zap.S().Infow(
			"http request",
			"method", r.Method,
			"url", r.URL.String(),
			"ip", r.RemoteAddr,
		)
	})
}
