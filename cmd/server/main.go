package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"internship-test-assignment/internal/config"
	"internship-test-assignment/internal/handler"
	"internship-test-assignment/internal/middleware"
	"internship-test-assignment/internal/repository"
	"internship-test-assignment/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	repo, err := repository.New(cfg.GetDSN())
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer repo.Close()

	teamService := service.NewTeamService(repo)
	userService := service.NewUserService(repo)
	prService := service.NewPullRequestService(repo)
	statsService := service.NewStatsService(repo)

	h := handler.New(teamService, userService, prService, statsService, repo, logger)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.Logger(logger))
	r.Use(middleware.Recoverer(logger))
	r.Use(chimw.Timeout(60 * time.Second))

	r.Get("/health", h.Health)
	r.Route("/team", func(r chi.Router) {
		r.Post("/add", h.AddTeam)
		r.Get("/get", h.GetTeam)
	})
	r.Route("/users", func(r chi.Router) {
		r.Post("/setIsActive", h.SetUserActive)
		r.Get("/getReview", h.GetUserReviews)
		r.Post("/deactivateTeam", h.DeactivateTeamMembers)
	})
	r.Route("/pullRequest", func(r chi.Router) {
		r.Post("/create", h.CreatePullRequest)
		r.Post("/merge", h.MergePullRequest)
		r.Post("/reassign", h.ReassignReviewer)
	})
	r.Get("/stats", h.GetStats)

	srv := &http.Server{
		Addr:    cfg.GetServerAddr(),
		Handler: r,
	}

	go func() {
		logger.Info("server started", "addr", cfg.GetServerAddr())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server startup error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("error during server shutdown", "error", err)
	}

	logger.Info("server stopped")
}
