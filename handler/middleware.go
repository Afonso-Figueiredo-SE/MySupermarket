package handler

import (
	"context"
	"net/http"
	"strings"
	"supermarket/internal/authenticator"
	"supermarket/repository"
)

type Middleware struct {
	authenticator *authenticator.Authenticator
}

func NewMiddleware(auth *authenticator.Authenticator) *Middleware {
	return &Middleware{
		authenticator: auth,
	}
}

// AuthenticationMiddleware is an HTTP middleware that checks for a valid JWT token provided
// in the Authorization header of the request.
func (m *Middleware) AuthenticationMiddleware(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		// Extract the token from the Authorization header
		// and verify if "Bearer" string is present
		authorizationHeader := r.Header.Get("Authorization")
		token := strings.Fields(authorizationHeader)
		if len(token) != 2 || strings.ToLower(token[0]) != "bearer" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		claims, err := m.authenticator.ValidateJWT(token[1])
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), "userID", claims.UserID)
		ctx = context.WithValue(ctx, "role", claims.Role)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// RoleAuthorizationMiddleware is an HTTP middleware that checks if the user is a administrator
func (m *Middleware) RoleAuthorizationMiddleware(next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		contextRole := r.Context().Value("role")
		role, ok := contextRole.(string)
		if !ok {
			http.Error(w, "Failed to retrieve user role", http.StatusInternalServerError)
			return
		}

		if role != string(repository.AdministratorRole) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	}
}
