// backend/internal/middleware/auth.go
package middleware

import (
	"context"
	"net/http"
	"os"
	"strings"

	"github.com/Sachdevabhavya/taskflow/backend/internal/util"
	"github.com/golang-jwt/jwt/v5"
)

// Define a custom type for context keys to avoid collisions
type contextKey string
const UserIDKey contextKey = "user_id"

// RequireAuth intercepts requests to ensure a valid JWT is present
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Extract the Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			util.WriteError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		// 2. Check if it's a Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			util.WriteError(w, http.StatusUnauthorized, "invalid authorization format")
			return
		}
		tokenString := parts[1]

		// 3. Parse and validate the token
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = "fallback_secret_do_not_use_in_prod"
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Ensure the signing method is what we expect
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			util.WriteError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		// 4. Extract claims (specifically user_id)
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			util.WriteError(w, http.StatusUnauthorized, "invalid token claims")
			return
		}

		userID, ok := claims["user_id"].(string)
		if !ok {
			util.WriteError(w, http.StatusUnauthorized, "user ID not found in token")
			return
		}

		// 5. Inject the user_id into the request context and pass to the next handler
		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}