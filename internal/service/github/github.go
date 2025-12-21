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

	"github.com/Jaixxer/orchestrator/internal/repository"
	"github.com/Jaixxer/orchestrator/internal/utils"
	"github.com/google/uuid"
)

type GithubService struct {
	db  *repository.DatabaseService
	rdb *repository.RedisService
}

func GithubNewService(db *repository.DatabaseService, rdb *repository.RedisService) *GithubService {
	return &GithubService{
		db:  db,
		rdb: rdb,
	}
}

func (s *GithubService) GenerateGithubOauthLink(ctx context.Context, userID string) string {
	state := utils.GenerateState()

	s.rdb.Set(ctx, "github_oauth_state_"+state, userID, 10*time.Minute)
	url := generateGithubOAuthURL(state)
	return url
}

func (s *GithubService) LinkGithubAccount(ctx context.Context, code string, state string) error {
	userID, err := s.rdb.Get(ctx, "github_oauth_state_"+state)
	fmt.Println("Fetched userID from redis:", userID)
	if err != nil {
		return err
	}
	if userID == "" {
		return errors.New("invalid state parameter")
	}
	go s.rdb.Delete(ctx, "github_oauth_state_"+state)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return err
	}

	// Check if user already has a GitHub account linked
	existingUser, err := s.db.GetUserByID(ctx, userUUID)
	if err != nil {
		return err
	}
	if existingUser.GithubID.Valid && existingUser.GithubID.String != "" {
		return errors.New("a GitHub account is already linked to this user")
	}

	token, err := exchangeCodeForToken(code)
	if err != nil {
		slog.Error("Failed to exchange code for token", slog.String("error", err.Error()))
		return err
	}
	user, err := fetchGitHubUser(token)
	if err != nil {
		slog.Error("Failed to fetch github user", slog.String("error", err.Error()))
		return err
	}
	_, err = s.db.LinkGithubToUser(ctx, userUUID, fmt.Sprintf("%d", user.ID), user.Login)
	if err != nil {
		return err
	}
	return nil
}

func getGithubInstallLink(state string) string {
	return os.Getenv("github_installation_url") + "?state=" + state
}
func generateGithubOAuthURL(state string) string {
	return os.Getenv("github_oauth_url") + "?client_id=" + os.Getenv("github_client_id") + "&scope=read:user&state=" + state
}

func exchangeCodeForToken(code string) (string, error) {
	data := url.Values{}
	data.Set("client_id", os.Getenv("github_client_id"))
	data.Set("client_secret", os.Getenv("github_client_secret"))
	data.Set("code", code)

	req, err := http.NewRequest(
		"POST",
		"https://github.com/login/oauth/access_token",
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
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

func fetchGitHubUser(token string) (*GitHubUser, error) {
	req, _ := http.NewRequest(
		"GET",
		"https://api.github.com/user",
		nil,
	)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var user GitHubUser
	json.NewDecoder(resp.Body).Decode(&user)

	if user.ID == 0 {
		return nil, errors.New("invalid github user")
	}

	return &user, nil
}

type GitHubUser struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}
