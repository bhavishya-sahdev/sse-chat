package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/db"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/services"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Missing token", http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := services.ValidateJWT(tokenStr)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Check if token exists in Redis (active session)
		_, err = db.RDB.Get(context.Background(), tokenStr).Result()
		if err != nil {
			http.Error(w, "Session expired", http.StatusUnauthorized)
			return
		}

		// Pass user_id into request context
		ctx := context.WithValue(r.Context(), "user_id", claims["user_id"])
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// SSEAuthMiddleware handles authentication for Server-Sent Events (token in URL params)
func SSEAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.URL.Query().Get("token")
		if tokenStr == "" {
			http.Error(w, "Missing token", http.StatusUnauthorized)
			return
		}

		claims, err := services.ValidateJWT(tokenStr)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Check if token exists in Redis (active session)
		_, err = db.RDB.Get(context.Background(), tokenStr).Result()
		if err != nil {
			http.Error(w, "Session expired", http.StatusUnauthorized)
			return
		}

		// Pass user_id into request context
		ctx := context.WithValue(r.Context(), "user_id", claims["user_id"])
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
