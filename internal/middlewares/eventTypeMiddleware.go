package middleware

import (
	"log/slog"
	"net/http"

	"github.com/Jaixxer/orchestrator/internal/utils"
)

func EventTypeMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			eventHeader := r.Header.Get("X-Github-Event")

			if eventHeader == "" {
				slog.Error("Event type header not found")
				utils.RespondError(w, 400, "Event type not found!")
				return
			}

			if eventHeader != "push" && eventHeader != "ping" {
				slog.Error("Unsupported event type", slog.String("event", eventHeader))
				utils.RespondError(w, 400, "Unsupported event type!")
				return
			}

			slog.Info("Event type validated", slog.String("event", eventHeader))
			next.ServeHTTP(w, r)
		})
	}
}
