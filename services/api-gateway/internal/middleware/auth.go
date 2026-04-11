package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"
	"xyliving-be/services/api-gateway/internal/response"
	"xyliving-be/services/api-gateway/pkg/types"
	authv1 "xyliving-be/shared/proto/auth/v1"
)

type contextKey string

const UserContextKey contextKey = "user"


func AuthMiddleware(jwtManager *types.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.JSONError(w, http.StatusUnauthorized,  "missing authorization header", "MISSING_AUTH_HEADER")
				return
			}
			log.Println("auth header: %v",authHeader)

			token := strings.TrimPrefix(authHeader, "Bearer ")

			claims, err := jwtManager.Verify(token)
			if err != nil {
				log.Println("ERR verify jwt: %v",err)
				response.JSONError(w, http.StatusUnauthorized, "invalid or expired token", "BAD_TOKEN")
				return
			}
			// extract sub
			userID, ok := claims["sub"].(string)
			if !ok {
				response.JSONError(w, http.StatusUnauthorized, "invalid token payload", "BAD_TOKEN")
				return
			}

			// extract roles
			var roles []string
			if rawRoles, ok := claims["roles"].([]interface{}); ok {
				for _, r := range rawRoles {
					if roleStr, ok := r.(string); ok {
						roles = append(roles, roleStr)
					}
				}
			}
			// inject user into context
			user := &authv1.User{
				Id:    userID,
				Roles: roles,
			}

			ctx := context.WithValue(r.Context(), UserContextKey, user)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
