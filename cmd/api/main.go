package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Jaixxer/orchestrator/internal/database"
	storage "github.com/Jaixxer/orchestrator/internal/database/s3"
	"github.com/Jaixxer/orchestrator/internal/handler"
	middleware "github.com/Jaixxer/orchestrator/internal/middlewares"
	"github.com/Jaixxer/orchestrator/internal/repository"
	"github.com/Jaixxer/orchestrator/internal/service"
	"github.com/Jaixxer/orchestrator/internal/service/github"
	"github.com/go-chi/chi"
	"github.com/joho/godotenv"
)

var wg sync.WaitGroup

func main() {
	godotenv.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Database connection
	dbConn, err := database.Connect(os.Getenv("database_url"))
	if err != nil {
		slog.Error("Failed to connect to database", slog.String("error", err.Error()))
		return
	}
	defer database.Close(dbConn)

	// Initialize database service
	queries := database.New(dbConn)
	databaseService := repository.NewDatabaseService(queries)

	// Redis connection
	redisDb, err := database.RedisConnect(os.Getenv("redis_url"), os.Getenv("redis_port"))
	if err != nil {
		slog.Error("Failed to connect to Redis", slog.String("error", err.Error()))
		return
	}
	defer database.RedisClose(redisDb)

	// Initialize Redis service
	redisService := repository.NewRedisService(redisDb)
	//Initialize S3 connection
	s3Service, err := storage.ConnectToLocalStack()
	if err != nil {
		slog.Error("Failed to connect to S3", slog.String("error", err.Error()))
		return
	}

	// Initialize services
	authService := service.AuthNewService(databaseService)
	githubService := github.GithubNewService(databaseService, redisService, s3Service)

	r := chi.NewRouter()
	r.Use(middleware.RateLimitMiddleware())
	r.Use(middleware.SizeLimitMiddleware())
	r.Use(middleware.BytesConversion())
	r.Use(middleware.RequestIdMiddleware())

	// Mount routes
	r.Mount("/auth", handler.RegisterAuthRoutes(authService))
	r.Mount("/github", handler.RegisterGithubRoutes(githubService))

	srv := &http.Server{
		Handler: r,
		Addr:    ":8080",
	}
	go func() {
		slog.Info("=== HTTP SERVER STARTED AT 8080 ===")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server error", slog.String("error", err.Error()))
		}
	}()

	shutdown, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	<-shutdown.Done()

	slog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", slog.String("error", err.Error()))
	}
	slog.Info("Waiting for ongoing goroutines to finish...")
	wg.Wait()
	slog.Info("Go routines finished")
	slog.Info("Server exiting")

}
