package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Jaixxer/orchestrator/internal/utils"
)

func JwtCheck() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			headers := r.Context().Value(HeaderKey).(http.Header)
			if headers.Get("Authorization") == "" {
				slog.Error("Authorization Header Not Found")
				utils.RespondError(w, 401, "User not authorised!")
				return
			}
			token := headers.Get("Authorization")
			if token == "" {
				slog.Error("Token Not Found")
				utils.RespondError(w, 401, "User not authorised!")
				return
			}
			token = strings.Replace(token, "Bearer ", "", 1)
			if token == "" {
				slog.Error("Token Not Found After Bearer Removal")
				utils.RespondError(w, 401, "User not authorised!")
				return
			}
			fmt.Println(token)
			decryptedToken, err := utils.ParseJwt(token)

			if err != nil {
				slog.Error("Token Decryption Failed", err)
				utils.RespondError(w, 401, "User not authorised!")
				return
			}
			username := decryptedToken["username"].(string)
			uuid := decryptedToken["uuid"].(string)
			if username == "" {
				slog.Error("Username Not Found In Token")
				utils.RespondError(w, 401, "User not authorised!")
				return
			}
			ctx := context.WithValue(r.Context(), "username", username)
			ctx = context.WithValue(ctx, "uuid", uuid)
			r = r.WithContext(ctx)
			next.ServeHTTP(w, r)
		})
	}
}
