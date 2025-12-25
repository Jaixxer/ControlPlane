package github

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/Jaixxer/orchestrator/internal/utils"
)

// services/github/webhooks.go
type webhookHandler func(ctx context.Context, payload map[string]any) error

func (h *GithubService) InstallationCreated(ctx context.Context, payload map[string]any) error {
	installationID := payload["installationID"].(int64)
	githubID := payload["github_id"].(int64)

	slog.Info("Processing installation created event", slog.Int64("github_id", githubID), slog.Int64("installation_id", installationID))

	_, err := h.db.UpdateUserInstallationID(context.Background(), strconv.FormatInt(githubID, 10), strconv.FormatInt(installationID, 10))
	if err != nil {
		slog.Error("Failed to update user installation ID", slog.Int64("github_id", githubID), slog.Any("error", err))
		return err
	}

	slog.Info("Installation created successfully", slog.Int64("github_id", githubID))
	return nil
}

func (h *GithubService) InstallationDeleted(ctx context.Context, payload map[string]any) error {
	githubID := payload["github_id"].(int64)

	slog.Info("Processing installation deleted event", slog.Int64("github_id", githubID))

	_, err := h.db.RemoveUserInstallationID(context.Background(), strconv.FormatInt(githubID, 10))
	if err != nil {
		slog.Error("Failed to remove user installation ID", slog.Int64("github_id", githubID), slog.Any("error", err))
		return err
	}

	slog.Info("Installation deleted successfully", slog.Int64("github_id", githubID))
	return nil
}

func (h *GithubService) InstallationSuspended(ctx context.Context, payload map[string]any) error {
	githubID := payload["github_id"].(int64)

	slog.Info("Processing installation suspended event", slog.Int64("github_id", githubID))

	_, err := h.db.RemoveUserInstallationID(context.Background(), strconv.FormatInt(githubID, 10))
	if err != nil {
		slog.Error("Failed to remove user installation ID", slog.Int64("github_id", githubID), slog.Any("error", err))
		return err
	}

	slog.Info("Installation suspended successfully", slog.Int64("github_id", githubID))
	return nil
}

func (h *GithubService) InstallationUnsuspended(ctx context.Context, payload map[string]any) error {
	installationID := payload["installationID"].(int64)
	githubID := payload["github_id"].(int64)

	slog.Info("Processing installation unsuspended event", slog.Int64("github_id", githubID), slog.Int64("installation_id", installationID))

	_, err := h.db.UpdateUserInstallationID(context.Background(), strconv.FormatInt(githubID, 10), strconv.FormatInt(installationID, 10))
	if err != nil {
		slog.Error("Failed to update user installation ID", slog.Int64("github_id", githubID), slog.Any("error", err))
		return err
	}

	slog.Info("Installation unsuspended successfully", slog.Int64("github_id", githubID))
	return nil
}

func (s *GithubService) HandlePushEvent(ctx context.Context, payload map[string]any) error {
	slog.Info("Starting push event processing")

	// Type assert payload values with better error handling
	ref, ok := payload["ref"].(string)
	if !ok {
		slog.Error("Failed to get ref from payload")
		return fmt.Errorf("invalid ref in payload")
	}

	before, ok := payload["before"].(string)
	if !ok {
		slog.Error("Failed to get before from payload")
		return fmt.Errorf("invalid before in payload")
	}

	after, ok := payload["after"].(string)
	if !ok {
		slog.Error("Failed to get after from payload")
		return fmt.Errorf("invalid after in payload")
	}

	repository_id, ok := payload["repository_id"].(int64)
	if !ok {
		slog.Error("Failed to get repository_id from payload")
		return fmt.Errorf("invalid repository_id in payload")
	}

	installationID, ok := payload["installationID"].(int64)
	if !ok {
		slog.Error("Failed to get installationID from payload")
		return fmt.Errorf("invalid installationID in payload")
	}

	github_id, ok := payload["github_id"].(int64)
	if !ok {
		slog.Error("Failed to get github_id from payload")
		return fmt.Errorf("invalid github_id in payload")
	}

	user_id, err := s.db.GetUserByGithubID(ctx, strconv.FormatInt(github_id, 10))
	if err != nil {
		slog.Error("Failed to get user by GitHub ID", slog.Int64("github_id", github_id), slog.Any("error", err))
		return fmt.Errorf("user not found for github_id %d: %w", github_id, err)
	}

	userID_string := user_id.ID.String()
	cleanRef := strings.ReplaceAll(ref, "/", "-")
	// S3 bucket names cannot contain underscores, only lowercase letters, numbers, hyphens and periods
	bucketName := strings.ToLower(userID_string + "-" + strconv.FormatInt(repository_id, 10) + "-" + cleanRef)

	slog.Info("Processing push event", slog.String("ref", ref), slog.String("before", before), slog.String("after", after), slog.Int64("repository_id", repository_id), slog.Int64("github_id", github_id))
	bucketExists, err := s.s3.BucketExists(ctx, bucketName)
	if err != nil {
		slog.Error("Failed to check bucket existence", slog.String("bucket", bucketName), slog.Any("error", err))
		return err
	}
	if !bucketExists {
		slog.Info("Creating S3 bucket for push event", slog.String("bucket", bucketName))
		err := s.s3.CreateBucket(ctx, bucketName)
		if err != nil {
			slog.Error("Failed to create S3 bucket", slog.String("bucket", bucketName), slog.Any("error", err))
			return err
		}
	}
	jwtToken, err := utils.GenerateGithubAppJWT(strconv.FormatInt(installationID, 10))
	if err != nil {
		slog.Error("Failed to generate GitHub App JWT", slog.Any("error", err))
		return err
	}

	archiveURL, ok := payload["archive_url"].(string)
	if !ok {
		slog.Error("Failed to get archive_url from payload")
		return fmt.Errorf("invalid archive_url in payload")
	}

	err = s.s3.StreamURLtoBucket(ctx, bucketName, after, archiveURL, jwtToken)
	if err != nil {
		slog.Error("Failed to stream archive to S3 bucket", slog.String("bucket", bucketName), slog.String("archive_url", archiveURL), slog.Any("error", err))
		return fmt.Errorf("failed to upload archive to S3: %w", err)
	}

	slog.Info("Successfully processed push event", slog.String("ref", ref), slog.String("bucket", bucketName), slog.String("commit", after))
	return nil
}

// user_id_repo_id_branch
