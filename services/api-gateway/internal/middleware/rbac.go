package middleware

import (
	"slices"
	"net/http"
	authv1 "xyliving-be/shared/proto/auth/v1"
)

func RequireRoles(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			user, ok := r.Context().Value(UserContextKey).(*authv1.User)
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			// check role match
			for _, userRole := range user.Roles {
				if slices.Contains(allowedRoles, userRole) {
						next.ServeHTTP(w, r)
						return
					}
			}

			http.Error(w, "forbidden", http.StatusForbidden)
		})
	}
}
