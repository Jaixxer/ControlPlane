package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"
)

type ctxKey string

const BodyKey ctxKey = "raw_body"

func BytesConversion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Invalid Body", http.StatusBadRequest)
			return
		}

		ctx := context.WithValue(r.Context(), BodyKey, body)

		r = r.WithContext(ctx)
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}
