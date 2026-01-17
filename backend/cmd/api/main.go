package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"portfolio-backend/internal/config"
	handler "portfolio-backend/internal/handler/http"
	"portfolio-backend/internal/infrastructure/auth"
	"portfolio-backend/internal/infrastructure/database"
	"portfolio-backend/internal/infrastructure/logger"
	"portfolio-backend/internal/infrastructure/repository"
	"portfolio-backend/internal/usecase"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	log := logger.New(cfg.App.Environment, cfg.App.Debug)
	defer log.Sync()

	log.Infow("starting application",
		"app", cfg.App.Name,
		"env", cfg.App.Environment,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.NewPostgresDB(ctx, &cfg.Database)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()
	log.Info("connected to database")

	jwtManager := auth.NewJWTManager(&cfg.JWT)

	userRepo := repository.NewUserRepository(db.Pool)
	sessionRepo := repository.NewSessionRepository(db.Pool)
	skillRepo := repository.NewSkillRepository(db.Pool)
	projectRepo := repository.NewProjectRepository(db.Pool)
	experienceRepo := repository.NewExperienceRepository(db.Pool)
	educationRepo := repository.NewEducationRepository(db.Pool)

	authUC := usecase.NewAuthUseCase(userRepo, sessionRepo, jwtManager, &cfg.JWT)
	skillUC := usecase.NewSkillUseCase(skillRepo)
	projectUC := usecase.NewProjectUseCase(projectRepo, skillRepo)
	experienceUC := usecase.NewExperienceUseCase(experienceRepo)
	educationUC := usecase.NewEducationUseCase(educationRepo)

	authHandler := handler.NewAuthHandler(authUC)
	skillHandler := handler.NewSkillHandler(skillUC)
	projectHandler := handler.NewProjectHandler(projectUC)
	experienceHandler := handler.NewExperienceHandler(experienceUC)
	educationHandler := handler.NewEducationHandler(educationUC)

	router := handler.NewRouter(handler.RouterConfig{
		Logger:            log,
		JWTManager:        jwtManager,
		AuthHandler:       authHandler,
		ProjectHandler:    projectHandler,
		SkillHandler:      skillHandler,
		ExperienceHandler: experienceHandler,
		EducationHandler:  educationHandler,
	})

	server := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      router.Setup(),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Infow("server starting", "addr", cfg.Server.Address())
		serverErrors <- server.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)

	case sig := <-shutdown:
		log.Infow("shutdown signal received", "signal", sig)

		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			server.Close()
			return fmt.Errorf("could not stop server gracefully: %w", err)
		}
	}

	log.Info("server stopped")
	return nil
}
