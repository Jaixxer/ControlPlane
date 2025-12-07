package middleware

import "net/http"

func EventTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		eventHeader := r.Header.Get("X-Github-Event")

		if eventHeader == "" {
			http.Error(w, "Invalid Event Header", http.StatusBadRequest)
			return
		}

		if eventHeader != "push" && eventHeader != "ping" {
			http.Error(w, "Event Type Not Supported", http.StatusBadRequest)
			return
		}

		next.ServeHTTP(w, r)
	})
}
