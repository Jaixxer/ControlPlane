package middleware

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"

	"github.com/Jaixxer/orchestrator/internal/utils"
)

type ctxKey int

const (
	BodyKey ctxKey = iota
	RequestIDKey
	HeaderKey
)

func BytesConversion() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				slog.Error("Error reading request body", slog.String("error", err.Error()))
				utils.RespondError(w, 400, "Error reading the body")
				return
			}
			headers := r.Header.Clone()
			ctx := context.WithValue(r.Context(), HeaderKey, headers)
			ctx = context.WithValue(ctx, BodyKey, body)

			r = r.WithContext(ctx)
			r.Body = io.NopCloser(bytes.NewReader(body))
			next.ServeHTTP(w, r)
		})
	}
}
