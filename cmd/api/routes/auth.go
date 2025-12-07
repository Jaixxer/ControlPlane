package routes

import (
	"encoding/json"
	"net/http"

	internal_routes "github.com/Jaixxer/orchestrator/internal/api"
	"github.com/go-chi/chi"
)

type ApiResponse[T any] struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
}
type AuthHandler struct {
	authService *internal_routes.AuthServices
}

func RegisterAuthRoutes(AuthService *internal_routes.AuthServices) chi.Router {
	r := chi.NewRouter()
	handler := &AuthHandler{
		authService: AuthService,
	}
	r.Post("/signup", handler.SignUpHandler)
	return r
}
func (s *AuthHandler) SignUpHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	jsonDecoder := json.NewDecoder(r.Body)
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	err := jsonDecoder.Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	jwtToken, err := s.authService.Signup(ctx, req.Username, req.Password)
	if err != nil {
		http.Error(w, "Failed to sign up user: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(201)
	response := ApiResponse[string]{
		Status:  "success",
		Message: "User signed up successfully",
		Data:    jwtToken,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
