package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORS(t *testing.T) {
	// Simple mock handler to confirm middleware cascades correctly down the chain
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("next_called"))
	})

	tests := []struct {
		name               string
		allowCredentials   bool
		origins            []string
		requestMethod      string
		requestOrigin      string
		expectedAllow      string
		expectedCredential string
		expectedStatus     int
		expectNext         bool
	}{
		{
			name:               "1. Default Config (No Args) - Standard GET",
			allowCredentials:   false,
			origins:            []string{},
			requestMethod:      http.MethodGet,
			requestOrigin:      "https://example.com",
			expectedAllow:      "*",
			expectedCredential: "",
			expectedStatus:     http.StatusOK,
			expectNext:         true,
		},
		{
			name:               "2. Default Config (No Args) - Preflight OPTIONS",
			allowCredentials:   false,
			origins:            []string{},
			requestMethod:      http.MethodOptions,
			requestOrigin:      "https://example.com",
			expectedAllow:      "*",
			expectedCredential: "",
			expectedStatus:     http.StatusOK,
			expectNext:         false, // Preflight stops at middleware
		},
		{
			name:               "3. Single Explicit Origin Match",
			allowCredentials:   false,
			origins:            []string{"https://trusted.com"},
			requestMethod:      http.MethodGet,
			requestOrigin:      "https://trusted.com",
			expectedAllow:      "https://trusted.com",
			expectedCredential: "",
			expectedStatus:     http.StatusOK,
			expectNext:         true,
		},
		{
			name:               "4. Multiple Origins - First Matches",
			allowCredentials:   false,
			origins:            []string{"https://a.com", "https://b.com", "https://c.com"},
			requestMethod:      http.MethodGet,
			requestOrigin:      "https://a.com",
			expectedAllow:      "https://a.com",
			expectedCredential: "",
			expectedStatus:     http.StatusOK,
			expectNext:         true,
		},
		{
			name:               "5. Multiple Origins - Middle Matches",
			allowCredentials:   false,
			origins:            []string{"https://a.com", "https://b.com", "https://c.com"},
			requestMethod:      http.MethodGet,
			requestOrigin:      "https://b.com",
			expectedAllow:      "https://b.com",
			expectedCredential: "",
			expectedStatus:     http.StatusOK,
			expectNext:         true,
		},
		{
			name:               "6. Multiple Origins - No Match",
			allowCredentials:   false,
			origins:            []string{"https://a.com", "https://b.com"},
			requestMethod:      http.MethodGet,
			requestOrigin:      "https://unauthorized.com",
			expectedAllow:      "", // Keeps empty header to block access
			expectedCredential: "",
			expectedStatus:     http.StatusOK,
			expectNext:         true,
		},
		{
			name:               "7. Multiple Origins - Wildcard Catchall Explicitly Allowed",
			allowCredentials:   false,
			origins:            []string{"https://a.com", "*"},
			requestMethod:      http.MethodGet,
			requestOrigin:      "https://random-site.com",
			expectedAllow:      "*",
			expectedCredential: "",
			expectedStatus:     http.StatusOK,
			expectNext:         true,
		},
		{
			name:               "8. Credentials True - With Explicit Origin Match",
			allowCredentials:   true,
			origins:            []string{"https://a.com", "https://b.com"},
			requestMethod:      http.MethodGet,
			requestOrigin:      "https://b.com",
			expectedAllow:      "https://b.com",
			expectedCredential: "true",
			expectedStatus:     http.StatusOK,
			expectNext:         true,
		},
		{
			name:               "9. Credentials True - Wildcard Default Safe Reflection",
			allowCredentials:   true,
			origins:            []string{},
			requestMethod:      http.MethodGet,
			requestOrigin:      "https://browser-client.com",
			expectedAllow:      "https://browser-client.com", // Dynamic reflection to satisfy browser security
			expectedCredential: "true",
			expectedStatus:     http.StatusOK,
			expectNext:         true,
		},
		{
			name:               "10. Credentials True - Multi-Origin Wildcard Safe Reflection",
			allowCredentials:   true,
			origins:            []string{"https://a.com", "*"},
			requestMethod:      http.MethodGet,
			requestOrigin:      "https://dynamic-client.com",
			expectedAllow:      "https://dynamic-client.com", // Dynamic reflection out of wildcard config rule
			expectedCredential: "true",
			expectedStatus:     http.StatusOK,
			expectNext:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			req := httptest.NewRequest(tt.requestMethod, "http://localhost/api/resource", nil)
			if tt.requestOrigin != "" {
				req.Header.Set("Origin", tt.requestOrigin)
			}
			rr := httptest.NewRecorder()

			// Act
			handler := CORS(nextHandler, tt.allowCredentials, tt.origins...)
			handler.ServeHTTP(rr, req)

			// Assert Status Codes
			if rr.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			// Assert CORS Allowed Origin header matching
			gotAllow := rr.Header().Get("Access-Control-Allow-Origin")
			if gotAllow != tt.expectedAllow {
				t.Errorf("expected Access-Control-Allow-Origin %q, got %q", tt.expectedAllow, gotAllow)
			}

			// Assert Credentials header matching
			gotCreds := rr.Header().Get("Access-Control-Allow-Credentials")
			if gotCreds != tt.expectedCredential {
				t.Errorf("expected Access-Control-Allow-Credentials %q, got %q", tt.expectedCredential, gotCreds)
			}

			// Assert Static Protocol Method Headers
			gotMethods := rr.Header().Get("Access-Control-Allow-Methods")
			expectedMethods := "POST, GET, OPTIONS, PUT, DELETE"
			if gotMethods != expectedMethods {
				t.Errorf("expected Access-Control-Allow-Methods %q, got %q", expectedMethods, gotMethods)
			}

			// Assert Static Protocol Headers configuration
			gotHeaders := rr.Header().Get("Access-Control-Allow-Headers")
			expectedHeaders := "Content-Type, Authorization"
			if gotHeaders != expectedHeaders {
				t.Errorf("expected Access-Control-Allow-Headers %q, got %q", expectedHeaders, gotHeaders)
			}

			// Assert Execution Pipeline Flow Control
			nextCalled := rr.Body.String() == "next_called"
			if nextCalled != tt.expectNext {
				t.Errorf("expected next handler execution state to be %t, got %t", tt.expectNext, nextCalled)
			}
		})
	}
}
