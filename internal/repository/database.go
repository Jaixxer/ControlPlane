package repository

import (
	"context"
	"fmt"

	"github.com/Jaixxer/orchestrator/internal/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type DatabaseService struct {
	db *database.Queries
}

func NewDatabaseService(db *database.Queries) *DatabaseService {
	return &DatabaseService{
		db: db,
	}
}

func (s *DatabaseService) LinkGithubToUser(ctx context.Context, userID uuid.UUID, githubID string, githubLogin string) (*database.User, error) {
	user, err := s.db.LinkGithubToUser(ctx, database.LinkGithubToUserParams{
		ID: userID,
		GithubID: pgtype.Text{
			String: githubID,
			Valid:  true,
		},
		GithubLogin: pgtype.Text{
			String: githubLogin,
			Valid:  true,
		},
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *DatabaseService) UpdateUserInstallationID(ctx context.Context, userID uuid.UUID, installationID string) (*database.User, error) {
	user, err := s.db.UpdateUserInstallationID(ctx, database.UpdateUserInstallationIDParams{
		ID: userID,
		InstallationID: pgtype.Text{
			String: installationID,
			Valid:  true,
		},
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *DatabaseService) CreateUser(ctx context.Context, username string, password string) (*database.User, error) {
	fmt.Println("Creating user:", username)
	uuid := uuid.New()
	fmt.Println("Generated UUID:", uuid)
	row, err := s.db.CreateUser(ctx, database.CreateUserParams{
		ID:           uuid,
		Username:     username,
		PasswordHash: password,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil

}

func (s *DatabaseService) FindUserByName(ctx context.Context, username string) (*database.User, error) {
	user, err := s.db.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *DatabaseService) GetUserByID(ctx context.Context, userID uuid.UUID) (*database.User, error) {
	user, err := s.db.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
