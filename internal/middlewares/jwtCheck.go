package middleware

import (
	"log/slog"
	"net/http"

	internal_routes "github.com/Jaixxer/orchestrator/internal/api"
	"github.com/Jaixxer/orchestrator/internal/job"
)

func JwtCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		token := r.Context().Value("token").(string)
		if token == "" {
			slog.Error("Token Not Found")
			internal_routes.RespondError(w, 401, "User not authorised!")
			return
		}
		decryptedToken, err := job.ParseJwt(token)
		if err != nil {
			slog.Error("Token Decryption Failed")
			internal_routes.RespondError(w, 401, "User not authorised!")
			return
		}
		username := decryptedToken["username"].(string)
		r.Header.Set("username", username)
		next.ServeHTTP(w, r)
	})
}
