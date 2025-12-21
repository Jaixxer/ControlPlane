package utils

import (
	"crypto/rsa"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func GenerateState() string {
	return uuid.New().String()
}

func GenerateGithubAppJWT(privateKey *rsa.PrivateKey, appID string) (string, error) {
	claims := jwt.MapClaims{
		"iat": time.Now().Add(-60 * time.Second).Unix(),
		"exp": time.Now().Add(10 * time.Minute).Unix(),
		"iss": appID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	jwtString, err := token.SignedString(privateKey)
	if err != nil {
		slog.Error("failed to sign JWT", slog.String("error", err.Error()))
		return "", err
	}
	return jwtString, nil
}
