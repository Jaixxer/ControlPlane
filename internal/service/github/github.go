// Goal of routes is to handle all the routing in golang
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	storage "github.com/Jaixxer/orchestrator/internal/database/s3"
	"github.com/Jaixxer/orchestrator/internal/repository"
	"github.com/Jaixxer/orchestrator/internal/utils"
	"github.com/google/uuid"
)

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	},
}

type GithubService struct {
	db           *repository.DatabaseService
	rdb          *repository.RedisService
	EventHandler map[string]webhookHandler
	s3           *storage.S3Service
}

func GithubNewService(db *repository.DatabaseService, rdb *repository.RedisService, s3 *storage.S3Service) *GithubService {
	service := &GithubService{
		db:  db,
		rdb: rdb,
		s3:  s3,
	}
	service.EventHandler = map[string]webhookHandler{
		"installation.created":   service.InstallationCreated,
		"installation.deleted":   service.InstallationDeleted,
		"installation.suspend":   service.InstallationSuspended,
		"installation.unsuspend": service.InstallationUnsuspended,
	}
	return service
}

func (s *GithubService) GenerateGithubOauthLink(ctx context.Context, userID string) string {
	state := utils.GenerateState()

	slog.Info("Generating GitHub OAuth link", slog.String("user_id", userID))

	s.rdb.Set(ctx, "github_oauth_state_"+state, userID, 10*time.Minute)
	url := generateGithubOAuthURL(state)
	return url
}

func (s *GithubService) LinkGithubAccount(ctx context.Context, code string, state string) error {
	// Add timeout to context
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Get user ID from Redis
	userID, err := s.rdb.Get(ctx, "github_oauth_state_"+state)
	if err != nil {
		slog.Error("Failed to get OAuth state from Redis", slog.String("error", err.Error()))
		return err
	}
	if userID == "" {
		slog.Warn("Invalid OAuth state parameter")
		return errors.New("invalid state parameter")
	}

	slog.Info("Linking GitHub account", slog.String("user_id", userID))

	// Delete state in background with recovery
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("Panic in redis delete goroutine", slog.Any("error", r))
			}
		}()
		delCtx := context.Background()
		if err := s.rdb.Delete(delCtx, "github_oauth_state_"+state); err != nil {
			slog.Error("Failed to delete oauth state", slog.String("error", err.Error()))
		}
	}()

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		slog.Error("Invalid user UUID", slog.String("user_id", userID), slog.String("error", err.Error()))
		return err
	}

	// Exchange code for token and fetch user info
	token, err := exchangeCodeForToken(ctx, code)
	if err != nil {
		slog.Error("Failed to exchange code for token", slog.String("error", err.Error()))
		return err
	}

	user, err := fetchGitHubUser(ctx, token)
	if err != nil {
		slog.Error("Failed to fetch github user", slog.String("error", err.Error()))
		return err
	}

	// Link GitHub account - let DB constraint handle duplicate check
	_, err = s.db.LinkGithubToUser(ctx, userUUID, fmt.Sprintf("%d", user.ID), user.Login)
	if err != nil {
		// Check if it's a duplicate constraint violation
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			slog.Warn("GitHub account already linked", slog.String("github_login", user.Login))
			return errors.New("a GitHub account is already linked to this user")
		}
		slog.Error("Failed to link GitHub account", slog.String("github_login", user.Login), slog.String("error", err.Error()))
		return err
	}

	slog.Info("GitHub account linked successfully", slog.String("user_id", userID), slog.String("github_login", user.Login))
	return nil
}

func getGithubInstallLink(state string) string {
	return os.Getenv("github_installation_url") + "?state=" + state
}
func generateGithubOAuthURL(state string) string {
	return os.Getenv("github_oauth_url") + "?client_id=" + os.Getenv("github_client_id") + "&scope=read:user&state=" + state
}

func exchangeCodeForToken(ctx context.Context, code string) (string, error) {
	data := url.Values{}
	data.Set("client_id", os.Getenv("github_client_id"))
	data.Set("client_secret", os.Getenv("github_client_secret"))
	data.Set("code", code)

	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		"https://github.com/login/oauth/access_token",
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var res struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}

	if res.Error != "" {
		return "", fmt.Errorf("github oauth error: %s (%s)", res.Error, res.ErrorDesc)
	}

	if res.AccessToken == "" {
		return "", errors.New("no access token returned by github")
	}

	return res.AccessToken, nil
}

func fetchGitHubUser(ctx context.Context, token string) (*GitHubUser, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		"GET",
		"https://api.github.com/user",
		nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	if user.ID == 0 {
		return nil, errors.New("invalid github user")
	}

	return &user, nil
}

type GitHubUser struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}
