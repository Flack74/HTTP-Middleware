package middleware

import (
	"net/http"

	"github.com/HTTP-Middleware/utils"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract the api key
		authHeader := r.Header.Get("Authorization")

		// Expected format: "Bearer <token>
		expected := "Bearer " + utils.API_KEY

		// Validate the Bearer token
		if authHeader != expected {
			http.Error(w, "Unauthorized - Missing or Invalid API key", http.StatusUnauthorized)
			return
		}
		// Log here
		next.ServeHTTP(w, r)
	})
}
