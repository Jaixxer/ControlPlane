package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"

	internal_routes "github.com/Jaixxer/orchestrator/internal/api"
)

type ctxKey int

const (
	BodyKey ctxKey = iota
	RequestIDKey
)

func BytesConversion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			internal_routes.RespondError(w, 400, "Error reading the body")
			return
		}

		ctx := context.WithValue(r.Context(), BodyKey, body)

		r = r.WithContext(ctx)
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}
