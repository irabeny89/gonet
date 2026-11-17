package middleware

import (
	"net/http"
	"time"

	"github.com/irabeny89/gonet/types"
)

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

// LogRequest returns a middleware that logs HTTP request details including
// including duration, method, path, remote address, and user agent. It wraps the
// next handler to capture timing metrics before invoking the subsequent
// handler in the chain.
func LogRequest(logger types.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now().UTC()
		rw := &responseWriter{ResponseWriter: w, status: 200} // default 200
		next.ServeHTTP(rw, r)
		elapsed := float64(time.Since(start).Milliseconds()) / 100

		logger.Info(
			"http-request",
			"elapsed_ms", elapsed,
			"status", rw.status, // <- now real
			"method", r.Method,
			"path", r.URL.Path,
			"remote", r.RemoteAddr,
			"user_agent", r.UserAgent(),
		)
	})
}
