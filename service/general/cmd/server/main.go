package main

import (
	"context"
	"log"
	"log/slog"
	"mmk/service/general/internal/config"
	"mmk/service/general/internal/features/auth"
	"mmk/service/general/internal/features/user"
	"mmk/service/general/internal/storage"
	router "mmk/service/general/internal/transport/router"

	"github.com/HELP-Studio-D/mrc"
	mw "github.com/HELP-Studio-D/mrc/middleware"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Info("No .env file found")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("error %v", err)
		return
	}

	engine, err := mrc.NewWithOptions(
		mrc.WithBindIP("0.0.0.0"),
		mrc.WithPort(uint16(cfg.Port)),
	)
	if err != nil {
		log.Fatalf("error %v", err)
		return
	}

	if err := engine.ConfigureAuth(mrc.AuthConfig{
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
	}); err != nil {
		log.Fatalf("error %v", err)
		return
	}

	extractToken := func(c *mrc.Context) (string, error) {
		authorization, exists := c.Request.GetOption("authorization")
		if !exists {
			return "", mrc.ErrTokenMissing
		}

		return mrc.ExtractBearerToken(authorization)
	}

	authMiddleware, err := engine.Auth.Middleware(extractToken)
	if err != nil {
		log.Fatalf("error %v", err)
		return
	}

	engine.Use(
		mw.Logger(),
		mw.Recovery(),
	)

	ctx := context.Background()

	store, err := storage.New(ctx, *cfg)
	if err != nil {
		log.Fatalf("error %v", err)
		return
	}
	defer store.Close()

	security, err := auth.New(engine.Auth)
	if err != nil {
		log.Fatalf("failed to initialize auth security: %v", err)
	}

	userPostgresRepo := user.New(store.DB)
	authPostgresRepo := auth.NewPostgres(store.DB)

	userUseCase := user.NewUseCase(userPostgresRepo)
	authUseCase := auth.NewAuthUseCase(
		authPostgresRepo,
		userPostgresRepo,
		security, // PasswordHasher
		security, // TokenIssuer
	)

	useCases := router.Dependencies{
		UserUseCase: userUseCase,
		AuthUseCase: authUseCase,
	}

	router.RegisterRoutes(engine, &useCases, authMiddleware)

	if err := engine.Run(); err != nil {
		log.Fatalf("error %v", err)
		return
	}
}
