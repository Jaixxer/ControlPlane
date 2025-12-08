package middleware

import (
	"net/http"

	internal_routes "github.com/Jaixxer/orchestrator/internal/api"
)

func EventTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		eventHeader := r.Header.Get("X-Github-Event")

		if eventHeader == "" {
			internal_routes.RespondError(w, 400, "Event type not found!")
			return
		}

		if eventHeader != "push" && eventHeader != "ping" {
			internal_routes.RespondError(w, 400, "Unsupported event type!")
			return
		}

		next.ServeHTTP(w, r)
	})
}
