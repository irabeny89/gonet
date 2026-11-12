package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/irabeny89/gonet/jwt"
	"github.com/irabeny89/gonet/types"
)

const AuthJWTCtxKey = "authJWTPayload"

// RequireAuthWithJWT returns an http.Handler that requires a valid JWT token in the Authorization header.
//
// Roles can be added for access control.
//
// If the token is valid, the auth payload will be stored in the context and can be retrieved using r.Context().Value(authPayloadKey).
func RequireAuthWithJWT(secret string, roles []string, next http.Handler, errLog types.Logger) http.Handler {
	checkRoles := func(allowList, userRoles []string) bool {
		for _, allow := range allowList {
			if slices.Contains(userRoles, allow) {
				return true
			}
		}
		return false
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")

		if !strings.HasPrefix(auth, "Bearer ") {
			if errLog != nil {
				errLog.Error("missing or invalid authorization schema")
			}
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(auth, "Bearer ")
		claims, err := jwt.ParseToken(secret, token)
		if err != nil {
			if errLog != nil {
				errLog.Error("failed to parse JWT", "err", err.Error())
			}
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		if len(roles) != 0 && !checkRoles(roles, claims.Roles) {
			if errLog != nil {
				errLog.Error("invalid roles", "want", roles, "got", claims.Roles)
			}
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		ctx := context.WithValue(r.Context(), AuthJWTCtxKey, claims.AuthPayload)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
