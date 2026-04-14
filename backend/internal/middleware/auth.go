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
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			util.WriteError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			util.WriteError(w, http.StatusUnauthorized, "invalid authorization format")
			return
		}
		tokenString := parts[1]

		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = "fallback_secret_do_not_use_in_prod"
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			util.WriteError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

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

		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}