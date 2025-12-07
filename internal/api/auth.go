package internal_routes

import (
	"context"
	"fmt"
	"os"

	"github.com/Jaixxer/orchestrator/internal/job"
)

type AuthServices struct {
	queries *job.DatabaseService
}

func NewService(queries *job.DatabaseService) *AuthServices {
	return &AuthServices{
		queries: queries,
	}
}

func (s *AuthServices) Signup(ctx context.Context, username string, password string) (string, error) {
	hashPassword, err := job.HashPassword(password)
	if err != nil {
		return "", err
	}
	fmt.Println("Hashed password:", hashPassword)
	_, err = s.queries.CreateUser(ctx, username, hashPassword)

	if err != nil {
		return "", err
	}
	fmt.Println("User created:", os.Getenv("jwt_secret"))
	jwtToken, err := job.CreateJwt(username, os.Getenv("jwt_secret"))
	if err != nil {
		return "", err
	}
	return jwtToken, nil

}
