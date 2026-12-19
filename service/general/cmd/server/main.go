
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mmk/service/general/internal/config"
	authFeature "mmk/service/general/internal/features/auth"
	userFeature "mmk/service/general/internal/features/user"
	"mmk/service/general/internal/storage"
	"mmk/service/general/internal/transport/router"

	"github.com/HELP-Studio-D/mrc"
	"github.com/joho/godotenv"
)

const (
	bindIP           = "0.0.0.0"
	dbStartupTimeout = 15 * time.Second
)

func main() {
	if err := run(); err != nil {
		slog.Error("general service stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() (runErr error) {
	if err := godotenv.Load(); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	dbCtx, cancelDB := context.WithTimeout(
		context.Background(),
		dbStartupTimeout,
	)

	store, err := storage.New(dbCtx, *cfg)
	cancelDB()

	if err != nil {
		return fmt.Errorf("initialize storage: %w", err)
	}

	defer func() {
		if err := store.Close(); err != nil {
			runErr = errors.Join(
				runErr,
				fmt.Errorf("close storage: %w", err),
			)
		}
	}()

	engine, err := mrc.NewWithOptions(
		mrc.WithBindIP(bindIP),
		mrc.WithPort(uint16(cfg.Port)),
	)
	if err != nil {
		return fmt.Errorf("create MRC engine: %w", err)
	}
	defer engine.Close()

	authConfig := mrc.AuthConfig{
		JWT: mrc.JWTConfig{
			SigningKey: []byte(cfg.JWTSecret),
			Issuer:     cfg.Issuer,
			Audience:   cfg.Audience,
			AccessTTL:  cfg.AccessTTL,
			Leeway:     cfg.Leeway,
		},
		Password: mrc.PasswordConfig{
			BcryptCost: cfg.BcryptCost,
		},
	}

	if _, err := mrc.NewAuthManager(authConfig); err != nil {
		return fmt.Errorf("validate auth config: %w", err)
	}

	engine.ConfigureAuth(authConfig)

	engine.Use(
		engine.Middleware.Logger(),
		engine.Middleware.Recovery(),
	)

	extractToken := func(c *mrc.Context) (string, error) {
		if c == nil || c.Request == nil {
			return "", mrc.ErrTokenMissing
		}

		authorization, exists := c.Request.GetOption("authorization")
		if !exists || authorization == "" {
			return "", mrc.ErrTokenMissing
		}

		return mrc.ExtractBearerToken(authorization)
	}

	authMiddleware, err := engine.Auth.Middleware(extractToken)
	if err != nil {
		return fmt.Errorf("create auth middleware: %w", err)
	}

	security, err := authFeature.New(engine.Auth)
	if err != nil {
		return fmt.Errorf("initialize security: %w", err)
	}

	userRepo := userFeature.New(store.DB)
	authRepo := authFeature.NewPostgres(store.DB)
	userUC := userFeature.NewUseCase(userRepo)

	authUC := authFeature.NewAuthUseCase(
		authRepo,
		userRepo,
		security,
		security,
	)

	dependencies := router.Dependencies{
		UserUseCase: userUC,
		AuthUseCase: authUC,
	}

	router.RegisterRoutes(
		engine,
		&dependencies,
		authMiddleware,
	)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	slog.Info(
		"general service starting",
		"bind_ip", bindIP,
		"port", cfg.Port,
	)

	// 12. Start server.
	if err := engine.Run(ctx); err != nil &&
		!errors.Is(err, context.Canceled) {
		return fmt.Errorf("run MRC engine: %w", err)
	}

	slog.Info("general service stopped")
	return nil
}
