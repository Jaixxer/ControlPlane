package database

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Job struct {
	ID             uuid.UUID `json:"id"`
	ProjectID      uuid.UUID `json:"project_id"`
	Status         string
	GitRef         string
	CommitHash     string
	ConfigSnapshot []byte
	WorkerID       pgtype.UUID
	TokenVersion   int32
	HeartbeatAt    pgtype.Timestamp
	StartedAt      pgtype.Timestamp
	FinishedAt     pgtype.Timestamp
	ExitCode       pgtype.Int4
	LogPath        pgtype.Text
	CreatedAt      pgtype.Timestamp
	UpdatedAt      pgtype.Timestamp
}

type Project struct {
	ID        uuid.UUID
	GithubID  int64
	Name      string
	RepoUrl   string
	CreatedAt pgtype.Timestamp
	UpdatedAt pgtype.Timestamp
}

func DatabaseProjectToUser(input Project) Project {
	return Project{
		ID:        input.ID,
		GithubID:  input.GithubID,
		Name:      input.Name,
		RepoUrl:   input.RepoUrl,
		CreatedAt: input.UpdatedAt,
		UpdatedAt: input.UpdatedAt,
	}
}

func DatabaseJobToUser(input Job) Job {
	return Job{
		ID:             input.ID,
		ProjectID:      input.ProjectID,
		Status:         input.Status,
		GitRef:         input.GitRef,
		CommitHash:     input.CommitHash,
		ConfigSnapshot: input.ConfigSnapshot,
		WorkerID:       input.WorkerID,
		TokenVersion:   input.TokenVersion,
		HeartbeatAt:    input.HeartbeatAt,
		StartedAt:      input.StartedAt,
		FinishedAt:     input.FinishedAt,
		ExitCode:       input.ExitCode,
		LogPath:        input.LogPath,
		CreatedAt:      input.CreatedAt,
		UpdatedAt:      input.UpdatedAt,
	}
}
