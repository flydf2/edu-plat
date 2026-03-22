package middleware

import (
	"net/http"
	"github.com/flydf2/edu-plat/services/aiagent-tools/pkg/logger"
)

func ApplyMiddleware(next http.Handler) http.Handler {
	return corsMiddleware(loggingMiddleware(next))
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Request received: %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		logger.Info("Request completed: %s %s", r.Method, r.URL.Path)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
