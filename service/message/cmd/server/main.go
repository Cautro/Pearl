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

	"mmk/service/message/cmd/authctx"
	"mmk/service/message/internal/config"
	"mmk/service/message/internal/features/chat"
	"mmk/service/message/internal/features/contact"
	"mmk/service/message/internal/features/message"
	"mmk/service/message/internal/storage"
	"mmk/service/message/internal/transport/channel"
	"mmk/service/message/internal/transport/router"

	"github.com/HELP-Studio-D/mrc"
	"github.com/joho/godotenv"
)

const (
	messageWorkerCount    = 8
	messageQueueCapacity  = 256
	messageJobTimeout     = 5 * time.Second
	workerShutdownTimeout = 3 * time.Minute
	storageStartupTimeout = 20 * time.Second
	chatAccessCacheTTL    = chat.DefaultChatAccessCacheTTL
)

func main() {
	if err := run(); err != nil {
		slog.Error("message service stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() (runErr error) {
	logger := slog.Default()

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	storageCtx, cancelStorage := context.WithTimeout(
		context.Background(),
		storageStartupTimeout,
	)

	store, err := storage.New(storageCtx, *cfg)
	cancelStorage()

	if err != nil {
		return fmt.Errorf("initialize storage: %w", err)
	}

	var (
		engine *mrc.Engine
		pool   *channel.WorkerPool
	)

	defer func() {
		if engine != nil {
			engine.Close()
		}

		if pool != nil {
			shutdownCtx, cancel := context.WithTimeout(
				context.Background(),
				workerShutdownTimeout,
			)

			shutdownErr := pool.Shutdown(shutdownCtx)
			cancel()

			if shutdownErr != nil {
				logger.Error(
					"worker pool graceful shutdown expired; waiting for active workers",
					"error", shutdownErr,
				)

				<-pool.Done()

				runErr = errors.Join(
					runErr,
					fmt.Errorf("shutdown worker pool: %w", shutdownErr),
				)
			}
		}

		if err := store.Close(); err != nil {
			runErr = errors.Join(
				runErr,
				fmt.Errorf("close storage: %w", err),
			)
		}
	}()

	chatRepo := chat.NewPostgresRepository(store.DB)
	messageRepo := message.NewPostgresRepository(store.DB)
	contactRepo := contact.NewPostgresRepository(store.DB)

	accessCache, err := chat.NewChatAccessCache(
		chatRepo,
		chatAccessCacheTTL,
	)
	if err != nil {
		return fmt.Errorf("create chat access cache: %w", err)
	}

	chatUC := chat.NewUseCase(chatRepo, accessCache)
	messageUC := message.NewUseCase(messageRepo, chatUC)
	contactUC := contact.NewUseCase(contactRepo)

	engine, err = mrc.NewWithOptions(
		mrc.WithBindIP("0.0.0.0"),
		mrc.WithPort(uint16(cfg.Port)),
	)
	if err != nil {
		return fmt.Errorf("create MRC engine: %w", err)
	}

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
		return fmt.Errorf("validate MRC auth config: %w", err)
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
		if !exists {
			return "", mrc.ErrTokenMissing
		}

		return mrc.ExtractBearerToken(authorization)
	}

	authMiddleware, err := engine.Auth.Middleware(extractToken)
	if err != nil {
		return fmt.Errorf("create JWT middleware: %w", err)
	}

	sessions := channel.NewSessionRegistry()
	delivery, err := channel.NewDelivery(engine.Low, sessions)
	if err != nil {
		return fmt.Errorf("create channel delivery: %w", err)
	}

	processor, err := channel.NewMessageProcessor(
		messageUC,
		chatUC,
		delivery,
	)
	if err != nil {
		return fmt.Errorf("create message processor: %w", err)
	}

	pool, err = channel.NewWorkerPool(
		messageWorkerCount,
		messageQueueCapacity,
		messageJobTimeout,
		processor,
		logger,
	)
	if err != nil {
		return fmt.Errorf("create message worker pool: %w", err)
	}

	deps := &router.Dependencies{
		ChatUseCase:    chatUC,
		MessageUseCase: messageUC,
		ContactUseCase: contactUC,

		Sessions:   sessions,
		WorkerPool: pool,
		Delivery:   delivery,

		ChannelAuth: authctx.New(engine.Auth),
		Config:      *cfg,
	}

	if err := router.RegisterRoutes(
		engine,
		deps,
		authMiddleware,
	); err != nil {
		return fmt.Errorf("register message routes: %w", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	logger.Info(
		"message service started",
		"bind_ip", "0.0.0.0",
		"port", cfg.Port,
		"workers", messageWorkerCount,
		"queue_capacity", messageQueueCapacity,
	)

	if err := engine.Run(ctx); err != nil &&
		!errors.Is(err, context.Canceled) {
		return fmt.Errorf("run MRC engine: %w", err)
	}

	logger.Info("message service stopped")
	return nil
}