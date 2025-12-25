package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func GenerateState() string {
	return uuid.New().String()
}

func GenerateGithubAppJWT(installationID string) (string, error) {
	// Get GitHub App ID from environment
	appID := os.Getenv("GITHUB_APP_ID")
	if appID == "" {
		return "", fmt.Errorf("GITHUB_APP_ID environment variable is required")
	}

	privateKey, err := PEMParser("/home/jaiveer/Desktop/orchestrator/deploymentorchaestration.2025-11-26.private-key.pem")
	if err != nil {
		slog.Error("failed to parse PEM file", slog.String("error", err.Error()))
		return "", err
	}

	// Create JWT for GitHub App authentication
	claims := jwt.MapClaims{
		"iat": time.Now().Add(-60 * time.Second).Unix(),
		"exp": time.Now().Add(10 * time.Minute).Unix(),
		"iss": appID, // Use App ID, not installation ID
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	jwtString, err := token.SignedString(privateKey)
	if err != nil {
		slog.Error("failed to sign JWT", slog.String("error", err.Error()))
		return "", err
	}

	// Now get installation access token
	installationToken, err := getInstallationAccessToken(jwtString, installationID)
	if err != nil {
		slog.Error("failed to get installation access token", slog.String("error", err.Error()))
		return "", err
	}

	return installationToken, nil
}

func getInstallationAccessToken(appJWT, installationID string) (string, error) {
	url := fmt.Sprintf("https://api.github.com/app/installations/%s/access_tokens", installationID)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer([]byte("{}")))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+appJWT)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("failed to get installation access token: %s", resp.Status)
	}

	var result struct {
		Token string `json:"token"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result.Token, nil
}
