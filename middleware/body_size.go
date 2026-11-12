// Package middleware provides HTTP middleware functions for request processing.
package middleware

import (
	"net/http"
)

// BodySize enforces a maximum body size on the incoming request.
// It wraps the request body with http.MaxBytesReader to limit the number of bytes read
// lazily during downstream processing (e.g., when the handler reads the body).
// If more than `limit` bytes are attempted to be read, it stops reading and sets an error
// so that the next handler will fail immediately.
// The response writer passed here is unused; this middleware focuses solely on input validation.
func BodySize(limit int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Wrap the body to enforce the limit lazily during downstream reads
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}
