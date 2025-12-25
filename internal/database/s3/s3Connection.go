package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type S3Service struct {
	client *s3.Client
}

// StreamURLtoBucket pipes data directly from a URL to S3
func (s *S3Service) StreamURLtoBucket(ctx context.Context, bucketName, objectKey, fileUrl string, jwtToken string) error {
	// A. Open connection to source (GitHub)
	// We use a standard client. Go automatically handles the redirect to
	// codeload.github.com and correctly drops the Bearer token (using the URL token instead).
	client := &http.Client{}

	req, err := http.NewRequest("GET", fileUrl, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Only send the token to the initial endpoint (api.github.com)
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("Failed to reach URL", slog.String("error", err.Error()))
		return fmt.Errorf("failed to reach url: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Read a bit of the body to see why it failed (useful for debugging 404s/401s)
		bodySample, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		slog.Error("Bad status from source",
			slog.String("status", resp.Status),
			slog.String("body", string(bodySample)),
		)
		return fmt.Errorf("bad status from source: %s", resp.Status)
	}

	// B. Setup stream to destination (S3)
	// 10m timeout is good for large repos
	uploadCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	var sizePtr *int64
	if resp.ContentLength > 0 {
		sizePtr = aws.Int64(resp.ContentLength)
	}

	slog.Info(fmt.Sprintf("Starting stream: %s -> %s/%s", fileUrl, bucketName, objectKey))

	// C. Execute the Pipe
	_, err = s.client.PutObject(uploadCtx, &s3.PutObjectInput{
		Bucket:        aws.String(bucketName),
		Key:           aws.String(objectKey),
		Body:          resp.Body, // <--- DIRECT PIPE
		ContentLength: sizePtr,
	})

	if err != nil {
		slog.Error("Streaming to S3 failed", slog.String("error", err.Error()))
		return fmt.Errorf("streaming failed: %w", err)
	}

	slog.Info("Streaming completed successfully")
	return nil
}

// CreateBucket creates a bucket if it doesn't exist
func (s *S3Service) CreateBucket(ctx context.Context, bucketName string) error {
	_, err := s.client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(bucketName),
	})

	// Handle "BucketAlreadyExists" or "BucketAlreadyOwnedByYou"
	if err != nil {
		var owned *types.BucketAlreadyOwnedByYou
		var exists *types.BucketAlreadyExists

		if errors.As(err, &owned) || errors.As(err, &exists) {
			// This is fine, we just wanted to ensure it exists
			return nil
		}
		return err
	}
	return nil
}

func (s *S3Service) BucketExists(ctx context.Context, bucketName string) (bool, error) {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucketName),
	})
	if err != nil {
		var notFoundErr *types.NotFound
		if errors.As(err, &notFoundErr) {
			return false, nil
		}
		// Sometimes S3 returns 404 but SDK wraps it differently,
		// but checking types.NotFound is the standard way.
		return false, err
	}
	return true, nil
}
