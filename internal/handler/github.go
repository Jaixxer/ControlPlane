package handler

import (
	"log/slog"
	"net/http"

	middleware "github.com/Jaixxer/orchestrator/internal/middlewares"
	"github.com/Jaixxer/orchestrator/internal/service/github"
	"github.com/Jaixxer/orchestrator/internal/utils"
	"github.com/go-chi/chi"
)

type GithubHandler struct {
	githubService *github.GithubService
}

func RegisterGithubRoutes(githubService *github.GithubService) chi.Router {
	r := chi.NewRouter()
	handler := &GithubHandler{
		githubService: githubService,
	}
	r.With(middleware.JwtCheck()).Get("/install-link", handler.GetGithubInstallLink)
	r.Get("/callback", handler.GithubCallbackHandler)
	return r
}

func (s *GithubHandler) GetGithubInstallLink(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user_id, err := ctx.Value("uuid").(string)
	if user_id == "" || err != true {
		slog.Error("User ID Not Found In Context. reqId:", slog.Any("reqId", ctx.Value(middleware.RequestIDKey)))
		utils.RespondError(w, 401, "User not authorised!")
		return
	}
	installLink := s.githubService.GenerateGithubOauthLink(ctx, user_id)
	var resp struct {
		InstallLink string `json:"install_link"`
	}
	resp.InstallLink = installLink
	utils.RespondSuccess(w, "Github Install Link generated successfully", resp)
}

func (s *GithubHandler) GithubWebhookHandler(w http.ResponseWriter, r *http.Request) {

}

func (s *GithubHandler) GithubCallbackHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	err := s.githubService.LinkGithubAccount(ctx, code, state)
	if err != nil {
		slog.Error("Failed to link github account", slog.String("error", err.Error()))
		utils.RespondError(w, 500, "Failed to link github account: "+err.Error())
		return
	}
	utils.RespondSuccess[interface{}](w, "Github account linked successfully", nil)
}
