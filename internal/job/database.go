package job

import (
	"context"
	"fmt"

	"github.com/Jaixxer/orchestrator/internal/database"
	"github.com/google/uuid"
)

type DatabaseService struct {
	db *database.Queries
}

func NewDatabaseService(db *database.Queries) *DatabaseService {
	return &DatabaseService{
		db: db,
	}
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
