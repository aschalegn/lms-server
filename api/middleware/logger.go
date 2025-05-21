package middlewares

import (
	"log"
	"net/http"
)

func LoggerMiddleware(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("method %s, path %s, headers: %v", r.Method, r.URL.Path, w.Header())
		next.ServeHTTP(w, r)
	}
}
