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
		slog.Error("Error hashing password", slog.Any("error", err))
		return "", errors.New("Unexpected error occured")
	}
	user, err := s.queries.CreateUser(ctx, username, hashPassword)

	if err != nil {
		return "", err
	}
	jwtToken, err := utils.CreateJwt(user.ID.String(), username, os.Getenv("jwt_secret"))
	if err != nil {
		return "", err
	}
	return jwtToken, nil

}
func (s *AuthServices) Signin(ctx context.Context, username string, password string) (string, error) {
	getUser, err := s.queries.FindUserByName(ctx, username)
	if err == pgx.ErrNoRows {
		slog.Error("User doesnt exist")
		return "", errors.New("User does not exist")
	}
	if err != nil {
		slog.Error("User doesnt exist", slog.Any("error", err))
		return "", err
	}
	err = utils.CompareHash(getUser.PasswordHash, password)
	if err != nil {
		slog.Error("Password not Correct")
		return "", err
	}
	token, err := utils.CreateJwt(getUser.ID.String(), getUser.Username, os.Getenv("jwt_secret"))
	if err != nil {
		slog.Error("Error creating JWT", slog.Any("error", err))
		return "", errors.New("Failed to create JWT token")
	}
	return token, nil
}
