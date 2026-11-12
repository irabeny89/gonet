package middleware

import "net/http"

// CORS middleware to handle Cross-Origin Resource Sharing (CORS) preflight and request headers.
//
// It dynamically determines the Access-Control-Allow-Origin based on configured allowed origins or wildcard support.
// When multiple origins are provided, it checks for an exact match; if "*" is present and credentials are allowed,
// it reflects the actual requesting origin instead of issuing a wildcard response to avoid leaking origin information.
// The function sets standard CORS headers including allowed methods, custom headers, and credential handling flags.
// It also includes short-circuiting logic for OPTIONS (preflight) requests to respond immediately without invoking the next handler.
func CORS(next http.HandlerFunc, allowCredentials bool, origin ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o := len(origin)
		requestOrigin := r.Header.Get("Origin")

		// 1. Determine and set the allowed origin
		if o > 1 {
			matched := false
			for _, allowed := range origin {
				if allowed == "*" {
					if allowCredentials && requestOrigin != "" {
						w.Header().Set("Access-Control-Allow-Origin", requestOrigin)
					} else {
						w.Header().Set("Access-Control-Allow-Origin", "*")
					}
					matched = true
					break
				}
				if requestOrigin == allowed {
					w.Header().Set("Access-Control-Allow-Origin", allowed)
					matched = true
					break
				}
			}
			if !matched {
				w.Header().Set("Access-Control-Allow-Origin", "")
			}
		} else if o == 1 {
			// If a single explicit origin is configured but doesn't match the request,
			// secure setups typically only reflect it if it matches, but keeping original logic:
			w.Header().Set("Access-Control-Allow-Origin", origin[0])
		} else {
			// No config arguments: default to wildcard behavior
			if allowCredentials && requestOrigin != "" {
				w.Header().Set("Access-Control-Allow-Origin", requestOrigin)
			} else {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			}
		}

		// 2. Set remaining standard CORS headers
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// 3. Handle Credentials header configuration safely
		if allowCredentials {
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}

		// Short-circuit Preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
