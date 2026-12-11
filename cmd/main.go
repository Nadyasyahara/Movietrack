package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"movietrack/internal/database"
	"movietrack/internal/handler"
	"movietrack/internal/middleware"
	"movietrack/internal/repository"
	"movietrack/internal/service"
)

func main() {
	cfg, err := database.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.NewMySQL(cfg)
	if err != nil {
		log.Fatalf("failed to connect to MySQL: %v", err)
	}
	defer db.Close()

	migCtx, migCancel := context.WithTimeout(context.Background(), 15*time.Second)
	if err := database.RunMigrations(migCtx, db); err != nil {
		migCancel()
		log.Fatalf("failed to run database migrations: %v", err)
	}
	migCancel()

	jwtManager := middleware.NewJWTManager(cfg.JWTSecret, cfg.JWTExpireHours)

	// Repositories
	userRepo := repository.NewUserRepository(db)
	genreRepo := repository.NewGenreRepository(db)
	titleRepo := repository.NewTitleRepository(db)
	watchlistRepo := repository.NewWatchlistRepository(db)
	reviewRepo := repository.NewReviewRepository(db)

	// Services
	authService := service.NewAuthService(userRepo, jwtManager)
	genreService := service.NewGenreService(genreRepo)
	titleService := service.NewTitleService(titleRepo, genreRepo)
	watchlistService := service.NewWatchlistService(watchlistRepo, titleRepo)
	reviewService := service.NewReviewService(reviewRepo, titleRepo)

	// Handlers
	router := handler.NewRouter(handler.RouterDeps{
		JWTManager: jwtManager,
		Auth:       handler.NewAuthHandler(authService),
		Genre:      handler.NewGenreHandler(genreService),
		Title:      handler.NewTitleHandler(titleService),
		Watchlist:  handler.NewWatchlistHandler(watchlistService),
		Review:     handler.NewReviewHandler(reviewService),
	})

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("MovieTrack server listening on http://localhost:%s (%s)", cfg.AppPort, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down MovieTrack server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
	log.Println("server stopped cleanly")
}
