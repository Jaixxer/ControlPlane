package service

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/Jaixxer/orchestrator/internal/repository"
	"github.com/Jaixxer/orchestrator/internal/utils"
	"github.com/jackc/pgx/v5"
)

type AuthServices struct {
	queries *repository.DatabaseService
}

func AuthNewService(queries *repository.DatabaseService) *AuthServices {
	return &AuthServices{
		queries: queries,
	}
}

func (s *AuthServices) Signup(ctx context.Context, username string, password string) (string, error) {
	hashPassword, err := utils.HashPassword(password)
	if err != nil {
		slog.Error("Failed to hash password", slog.String("username", username), slog.Any("error", err))
		return "", errors.New("unexpected error occurred")
	}

	user, err := s.queries.CreateUser(ctx, username, hashPassword)
	if err != nil {
		slog.Error("Failed to create user", slog.String("username", username), slog.String("error", err.Error()))
		return "", err
	}

	jwtToken, err := utils.CreateJwt(user.ID.String(), username, os.Getenv("jwt_secret"))
	if err != nil {
		slog.Error("Failed to create JWT token", slog.String("username", username), slog.Any("error", err))
		return "", err
	}

	return jwtToken, nil
}
func (s *AuthServices) Signin(ctx context.Context, username string, password string) (string, error) {
	getUser, err := s.queries.FindUserByName(ctx, username)
	if err == pgx.ErrNoRows {
		slog.Warn("Signin attempt for non-existent user", slog.String("username", username))
		return "", errors.New("user does not exist")
	}
	if err != nil {
		slog.Error("Failed to fetch user", slog.String("username", username), slog.Any("error", err))
		return "", err
	}

	err = utils.CompareHash(getUser.PasswordHash, password)
	if err != nil {
		slog.Warn("Invalid password attempt", slog.String("username", username))
		return "", errors.New("invalid credentials")
	}

	token, err := utils.CreateJwt(getUser.ID.String(), getUser.Username, os.Getenv("jwt_secret"))
	if err != nil {
		slog.Error("Failed to create JWT token", slog.String("username", username), slog.Any("error", err))
		return "", errors.New("failed to create JWT token")
	}

	return token, nil
}
