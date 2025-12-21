package middleware

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"

	"github.com/Jaixxer/orchestrator/internal/utils"
)

func SizeLimitMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, 25*1024*1024)
			body, err := io.ReadAll(r.Body)
			if err != nil {
				slog.Error("Request body too large")
				utils.RespondError(w, 413, "Request body too large")
				return
			}
			// }
			// if len(body) == 0 {
			// 	slog.Error("Empty request body")
			// 	utils.RespondError(w, 400, "Empty request body")
			// 	return
			// }

			r.Body = io.NopCloser(bytes.NewBuffer(body))

			next.ServeHTTP(w, r)
		})
	}
}
