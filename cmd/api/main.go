package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/Jaixxer/orchestrator/cmd/api/routes"
	internal_routes "github.com/Jaixxer/orchestrator/internal/api"
	"github.com/Jaixxer/orchestrator/internal/database"
	"github.com/Jaixxer/orchestrator/internal/job"
	middleware "github.com/Jaixxer/orchestrator/internal/middlewares"
	"github.com/go-chi/chi"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	logger := slog.New(slog.NewJSONHandler(log.Writer(), nil))
	r := chi.NewRouter()
	dbConn, err := database.Connect(os.Getenv("database_url"))
	queries := database.New(dbConn)
	databaseService := job.NewDatabaseService(queries)
	authService := internal_routes.NewService(databaseService, logger)
	r.Use(middleware.RateLimitMiddleware)
	r.Use(middleware.SizeLimitMiddleware)
	r.Use(middleware.BytesConversion)
	r.Use(middleware.RequestIdMiddleware)
	r.Mount("/auth", routes.RegisterAuthRoutes(authService))
	if err != nil {
		logger.Error("Failed to connect to database", slog.String("error", err.Error()))
		return
	}
	defer database.Close(dbConn)
	srv := &http.Server{
		Handler: r,
		Addr:    ":8080",
	}

	logger.Info("HTTP SERVER STARTED AT 8080")
	srv.ListenAndServe()

}
