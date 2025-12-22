package helper

import (
	"context"
	"log"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

var JwtSecret = []byte("my-secret-key")

func AuthMiddleware(requiredRole string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("DEBUG Authorization:", r.Header.Get("Authorization"))

		tokenStr := r.Header.Get("Authorization")
		if tokenStr == "" {
			http.Error(w, "Missing token", http.StatusUnauthorized)
			return
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			return JwtSecret, nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Invalid token claims", http.StatusUnauthorized)
			return
		}

		role, ok := claims["role"].(string)
		if !ok || role != requiredRole {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}

		// attach staff_id for staff routes
		if requiredRole == "staff" {
			if staffID, ok := claims["staff_id"].(float64); ok {
				ctx := context.WithValue(r.Context(), "staff_id", int(staffID))
				r = r.WithContext(ctx)
			}
		}

		next(w, r)
	}
}
