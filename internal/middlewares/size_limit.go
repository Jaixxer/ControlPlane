package middleware

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"

	internal_routes "github.com/Jaixxer/orchestrator/internal/api"
)

func SizeLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 25*1024*1024)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			slog.Error("Request body too large")
			internal_routes.RespondError(w, 413, "Request body too large")
			return
		}
		if len(body) == 0 {
			slog.Error("Empty request body")
			internal_routes.RespondError(w, 400, "Empty request body")
			return
		}

		r.Body = io.NopCloser(bytes.NewBuffer(body))

		next.ServeHTTP(w, r)
	})
}
