// Package middleware basically comprises of all the middlewares that will be used
// THis MIGHT CHANGE
package middleware

import (
	hmac2 "crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http"
	"strings"
)

func HmacVerification(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sigHeader := r.Header.Get("X-Hub-Signature-256")
		if sigHeader == "" {
			log.Println("X-Hub-Signature-256 NOT FOUND")
			http.Error(w, "Invalid Headers", 400)
			return
		}
		sigHex := strings.TrimPrefix(sigHeader, "sha256=")
		receivedHmac, err := hex.DecodeString(sigHex)
		if err != nil {
			http.Error(w, "Invalid Headers", 400)
			return
		}
		rawReqBody := r.Context().Value(BodyKey)
		reqBody, ok := rawReqBody.([]byte)
		if !ok {
			http.Error(w, "Invalid Body", 400)
			return
		}
		hmac := hmac2.New(sha256.New, []byte("webhook1234"))
		hmac.Write(reqBody)
		expectedHmac := hmac.Sum(nil)

		isEqual := hmac2.Equal(receivedHmac, expectedHmac)
		if !isEqual {
			http.Error(w, "Invalid Headers", 400)
			return
		}

		next.ServeHTTP(w, r)
	})
}
