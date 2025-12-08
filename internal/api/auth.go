package internal_routes

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/Jaixxer/orchestrator/internal/job"
	"github.com/jackc/pgx/v5"
)

type AuthServices struct {
	queries *job.DatabaseService
	logger  *slog.Logger
}

func NewService(queries *job.DatabaseService, logger *slog.Logger) *AuthServices {
	return &AuthServices{
		queries: queries,
		logger:  logger,
	}
}

func (s *AuthServices) Signup(ctx context.Context, username string, password string) (string, error) {

	hashPassword, err := job.HashPassword(password)
	if err != nil {
		s.logger.Error("Error hashing password", slog.Any("error", err))
		return "", errors.New("Unexpected error occured")
	}
	_, err = s.queries.CreateUser(ctx, username, hashPassword)

	if err != nil {
		return "", err
	}
	jwtToken, err := job.CreateJwt(username, os.Getenv("jwt_secret"))
	if err != nil {
		return "", err
	}
	return jwtToken, nil

}
func (s *AuthServices) Signin(ctx context.Context, username string, password string) (string, error) {
	getUser, err := s.queries.FindUserByName(ctx, username)
	if err == pgx.ErrNoRows {
		s.logger.Error("User doesnt exist")
		return "", errors.New("User does not exist")
	}
	if err != nil {
		s.logger.Error("User doesnt exist", slog.Any("error", err))
		return "", err
	}
	err = job.CompareHash(getUser.PasswordHash, password)
	if err != nil {
		s.logger.Error("Password not Correct")
		return "", err
	}
	token, err := job.CreateJwt(getUser.Username, os.Getenv("jwt_secret"))
	if err != nil {
		s.logger.Error("Error creating JWT", slog.Any("error", err))
		return "", errors.New("Failed to create JWT token")
	}
	return token, nil
}
