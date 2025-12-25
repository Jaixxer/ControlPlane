package handler

import (
	"bytes"
	"encoding/json"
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

type Payload struct {
	Action       string `json:"action"`
	Installation struct {
		ID      int64 `json:"id"`
		Account struct {
			ID int64 `json:"id"`
		} `json:"account"`
	} `json:"installation"`
}

func RegisterGithubRoutes(githubService *github.GithubService) chi.Router {
	r := chi.NewRouter()
	handler := &GithubHandler{
		githubService: githubService,
	}
	r.With(middleware.JwtCheck()).Get("/install-link", handler.GetGithubInstallLink)
	r.Get("/callback", handler.GithubCallbackHandler)
	r.With(middleware.HmacVerification()).Post("/api/webhook", handler.HandleWebhook)
	return r
}

func (s *GithubHandler) GetGithubInstallLink(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user_id, err := ctx.Value("uuid").(string)
	if user_id == "" || err != true {
		slog.Warn("Unauthorized request to get GitHub install link", slog.Any("reqId", ctx.Value(middleware.RequestIDKey)))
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

func (s *GithubHandler) GithubCallbackHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	slog.Info("GitHub OAuth callback received")

	err := s.githubService.LinkGithubAccount(ctx, code, state)
	if err != nil {
		slog.Error("Failed to link github account", slog.String("error", err.Error()))
		utils.RespondError(w, 500, "Failed to link github account: "+err.Error())
		return
	}

	slog.Info("GitHub account linked via callback")
	utils.RespondSuccess[interface{}](w, "Github account linked successfully", nil)
}

func (s *GithubHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	headers, ok := ctx.Value(middleware.HeaderKey).(http.Header)
	if !ok {
		slog.Error("Headers not found in context")
		utils.RespondError(w, 400, "Headers not found!")
		return
	}
	eventType := headers.Get("X-GitHub-Event")
	switch eventType {
	case "installation":
		s.AppWebhookHandler(w, r)
	case "push":
		s.EventHandler(w, r)
	default:
		slog.Error("Unexpected Event Type")
		utils.RespondError(w, 400, "Unexpected event")
	}

}

func (s *GithubHandler) AppWebhookHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var p Payload
	slog.Info("=== WEBHOOK RECEIVED ===", slog.String("method", r.Method), slog.String("path", r.URL.Path))
	eventType := "installation"
	body := ctx.Value(middleware.BodyKey).([]byte)
	jsonDecoder := json.NewDecoder(bytes.NewReader(body))
	err := jsonDecoder.Decode(&p)
	if err != nil {
		slog.Error("Failed to decode webhook payload", slog.String("error", err.Error()))
		utils.RespondError(w, 400, "Invalid webhook payload: "+err.Error())
		return
	}
	action := p.Action
	github_id := p.Installation.Account.ID

	handler := s.githubService.EventHandler[eventType+"."+action]
	if handler == nil {
		slog.Error("No handler found for event type and action", slog.String("eventType", eventType), slog.String("action", action))
		utils.RespondError(w, 400, "No handler found for this event!")
		return
	}
	payload := map[string]any{
		"installationID": p.Installation.ID,
		"github_id":      github_id,
	}
	err = handler(ctx, payload)
	if err != nil {
		slog.Error("Failed to handle webhook event", slog.String("error", err.Error()))
		utils.RespondError(w, 500, "Failed to handle webhook event: "+err.Error())
		return
	}
	utils.RespondSuccess[interface{}](w, "Webhook event handled successfully", nil)
}

func (s *GithubHandler) EventHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	bodyData := ctx.Value(middleware.BodyKey).([]byte)
	var p github.PushEventData
	jsonData := json.NewDecoder(bytes.NewReader(bodyData))
	err := jsonData.Decode(&p)
	if err != nil {
		slog.Error("Error decoding json", err)
		utils.RespondError(w, 400, "Error decoding JSON")
		return
	}
	archive_url := "https://api.github.com/repos/" + p.Repository.Owner.Name + "/" + p.Repository.Name + "/zipball/" + p.Ref
	payload := map[string]any{
		"ref":            p.Ref,
		"before":         p.Before,
		"after":          p.After,
		"repository_id":  p.Repository.ID,
		"installationID": p.Installation.ID,
		"github_id":      p.Repository.Owner.ID,
		"archive_url":    archive_url,
	}
	err = s.githubService.HandlePushEvent(ctx, payload)
	if err != nil {
		slog.Error("Failed to handle push event", slog.String("error", err.Error()))
		utils.RespondError(w, 500, "Failed to handle push event: "+err.Error())
		return
	}
	utils.RespondSuccess[interface{}](w, "Push event handled successfully", nil)
}
