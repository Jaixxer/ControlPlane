// Package middleware basically comprises of all the middlewares that will be used
// THis MIGHT CHANGE
package middleware

import (
	hmac2 "crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"

	internal_routes "github.com/Jaixxer/orchestrator/internal/api"
)

func HmacVerification(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sigHeader := r.Header.Get("X-Hub-Signature-256")
		if sigHeader == "" {
			slog.Error("X-Hub-Signature-256 NOT FOUND")
			internal_routes.RespondError(w, 400, "X-Hub-Signature-256 NOT FOUND")
			return
		}
		sigHex := strings.TrimPrefix(sigHeader, "sha256=")
		receivedHmac, err := hex.DecodeString(sigHex)
		if err != nil {
			slog.Error("Invalid Signature Header")
			internal_routes.RespondError(w, 400, "Invalid Signature Header")
			return
		}
		rawReqBody := r.Context().Value(BodyKey)
		reqBody, ok := rawReqBody.([]byte)
		if !ok {
			slog.Error("Could not read request body from context")
			internal_routes.RespondError(w, 400, "Could not read request body from context")
			return
		}
		hmac := hmac2.New(sha256.New, []byte("webhook1234"))
		hmac.Write(reqBody)
		expectedHmac := hmac.Sum(nil)

		isEqual := hmac2.Equal(receivedHmac, expectedHmac)
		if !isEqual {
			slog.Error("HMAC Verification Failed")
			internal_routes.RespondError(w, 401, "HMAC Verification Failed")
			return
		}

		next.ServeHTTP(w, r)
	})
}
