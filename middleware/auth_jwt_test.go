package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	cJWT "github.com/irabeny89/gonet/jwt"
	"github.com/irabeny89/gonet/middleware"
)

func TestRequireAuthWithJWT(t *testing.T) {
	secret := "super-secret-key"
	wrongSecret := "wrong-secret-key"

	// Helper to generate real tokens using your exact jwt package structures
	generateTestToken := func(sec string, userID, email string, roles []string) string {
		claims := cJWT.JWTClaims{
			AuthPayload: &cJWT.AuthPayload{
				UserID: userID,
				Email:  email,
				Roles:  roles,
			},
			// Fix: Do not leave this nil! Initialize it properly.
			RegisteredClaims: *cJWT.NewJWTRegisteredClaims(&cJWT.JWTRegisteredClaimsOptions{
				ExpiresAt: 1 * time.Hour,
			}),
		}
		tokenString, _ := claims.GenerateToken(sec)
		return tokenString
	}

	// Simple downstream handler that verifies the correct data payload was injected into context
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middleware.AuthJWTCtxKey)
		payload, ok := val.(*cJWT.AuthPayload)
		if !ok || payload == nil {
			t.Error("Expected *jwt.AuthPayload in context, got nil or wrong type")
			return
		}
		if payload.UserID != "user_123" {
			t.Errorf("Expected UserID user_123 in context, got %s", payload.UserID)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})

	tests := []struct {
		name           string
		secret         string
		requiredRoles  []string
		token          string
		expectedStatus int
	}{
		{
			name:           "Valid token, roles match authorized list",
			secret:         secret,
			requiredRoles:  []string{"admin"},
			token:          "Bearer " + generateTestToken(secret, "user_123", "admin@test.com", []string{"admin", "user"}),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Valid token, roles open (empty requirement allows access)",
			secret:         secret,
			requiredRoles:  []string{},
			token:          "Bearer " + generateTestToken(secret, "user_123", "user@test.com", []string{"user"}),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid signature (signed with incorrect secret)",
			secret:         secret,
			requiredRoles:  []string{"admin"},
			token:          "Bearer " + generateTestToken(wrongSecret, "user_123", "admin@test.com", []string{"admin"}),
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Malformed Authorization header (Missing Bearer prefix)",
			secret:         secret,
			requiredRoles:  []string{"admin"},
			token:          generateTestToken(secret, "user_123", "admin@test.com", []string{"admin"}),
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Role mismatch (token lacks target endpoint roles)",
			secret:         secret,
			requiredRoles:  []string{"admin"},
			token:          "Bearer " + generateTestToken(secret, "user_123", "user@test.com", []string{"user"}),
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize the middleware handler unit
			mw := middleware.RequireAuthWithJWT(tt.secret, tt.requiredRoles, nextHandler, nil)

			// Construct fake HTTP Request and Response recorder
			req := httptest.NewRequest(http.MethodGet, "/protected-route", nil)
			if tt.token != "" {
				req.Header.Set("Authorization", tt.token)
			}
			rec := httptest.NewRecorder()

			// Run request pipeline
			mw.ServeHTTP(rec, req)

			// Code execution status validation
			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}
		})
	}
}
