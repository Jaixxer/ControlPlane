package handler

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"

	middleware "github.com/Jaixxer/orchestrator/internal/middlewares"
	"github.com/Jaixxer/orchestrator/internal/service"
	"github.com/Jaixxer/orchestrator/internal/utils"
	"github.com/go-chi/chi"
)

type AuthHandler struct {
	authService *service.AuthServices
}

func RegisterAuthRoutes(AuthService *service.AuthServices) chi.Router {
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
		utils.RespondError(w, 400, "Username and Password should not be empty")
		return
	}

	if err != nil {
		utils.RespondError(w, 400, "Invalid request payload")
		return
	}

	slog.Info("User signup attempt", slog.String("username", req.Username))

	jwtToken, err := s.authService.Signup(ctx, req.Username, req.Password)
	if err != nil {
		slog.Error("Signup failed", slog.String("username", req.Username), slog.String("error", err.Error()))
		utils.RespondError(w, 500, "Failed to sign up user: "+err.Error())
		return
	}

	slog.Info("User signed up successfully", slog.String("username", req.Username))
	utils.RespondSuccess(w, "User signed up successfully", jwtToken)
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
		utils.RespondError(w, 400, "Invalid request payload")
		return
	}
	if req.Username == "" || req.Password == "" {
		utils.RespondError(w, 400, "Username and Password should not be empty")
		return
	}

	slog.Info("User signin attempt", slog.String("username", req.Username))

	jwtToken, err := s.authService.Signin(ctx, req.Username, req.Password)
	if err != nil {
		slog.Warn("Signin failed", slog.String("username", req.Username), slog.String("error", err.Error()))
		utils.RespondError(w, 401, "Failed to sign in user: "+err.Error())
		return
	}

	slog.Info("User signed in successfully", slog.String("username", req.Username))
	utils.RespondSuccess(w, "User signed in successfully", jwtToken)
}
