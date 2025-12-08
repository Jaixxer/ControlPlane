package routes

import (
	"bytes"
	"encoding/json"
	"net/http"

	internal_routes "github.com/Jaixxer/orchestrator/internal/api"
	middleware "github.com/Jaixxer/orchestrator/internal/middlewares"
	"github.com/go-chi/chi"
)

type AuthHandler struct {
	authService *internal_routes.AuthServices
}

func RegisterAuthRoutes(AuthService *internal_routes.AuthServices) chi.Router {
	r := chi.NewRouter()
	handler := &AuthHandler{
		authService: AuthService,
	}
	r.Post("/signup", handler.SignUpHandler)
	r.Post("/signin", handler.SigninHandler)
	return r
}

func (s *AuthHandler) SignUpHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	bytesBody := (ctx.Value(middleware.BodyKey).([]byte))
	jsonDecoder := json.NewDecoder(bytes.NewReader(bytesBody))
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	err := jsonDecoder.Decode(&req)
	if req.Username == "" || req.Password == "" {
		internal_routes.RespondError(w, 400, "Username and Password should not be empty")
		return
	}

	if err != nil {
		internal_routes.RespondError(w, 400, "Invalid request payload")
		return
	}
	jwtToken, err := s.authService.Signup(ctx, req.Username, req.Password)
	if err != nil {
		internal_routes.RespondError(w, 500, "Failed to sign up user: "+err.Error())
		return
	}
	internal_routes.RespondSuccess(w, "User signed up successfully", jwtToken)
}

func (s *AuthHandler) SigninHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	bytesBody := ctx.Value(middleware.BodyKey).([]byte)
	jsonDecoder := json.NewDecoder(bytes.NewReader(bytesBody))
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	err := jsonDecoder.Decode(&req)
	if err != nil {
		internal_routes.RespondError(w, 400, "Invalid request payload")
		return
	}
	if req.Username == "" || req.Password == "" {
		internal_routes.RespondError(w, 400, "Username and Password should not be empty")
		return
	}
	jwtToken, err := s.authService.Signin(ctx, req.Username, req.Password)
	if err != nil {
		internal_routes.RespondError(w, 401, "Failed to sign in user: "+err.Error())
		return
	}
	internal_routes.RespondSuccess(w, "User signed in successfully", jwtToken)
}
