package router

import (
	//"mmk/service/general/internal/config"
	"mmk/service/general/internal/features/auth"
	"mmk/service/general/internal/features/user"
	handlers "mmk/service/general/internal/transport/handler"

	"github.com/HELP-Studio-D/mrc"
)

type UseCase struct {
	UserUseCase	*user.UserUseCase
	AuthUseCase *auth.AuthUseCase
}

func RegisterRoutes(engine *mrc.Engine, useCases *UseCase, authMiddleware mrc.HandlerFunc) {
	registerPublicRoute(engine, useCases)
	registerUserRoute(engine, useCases, authMiddleware)
}

func registerPublicRoute(engine *mrc.Engine, useCases *UseCase) {
	engine.Handle("register", handlers.Register(useCases.AuthUseCase))
	engine.Handle("login", handlers.Login(useCases.AuthUseCase))
}

func registerUserRoute(engine *mrc.Engine, useCases *UseCase, authMiddleware mrc.HandlerFunc) {
	api := engine.Group("api", authMiddleware)
	{
		api.Handle("me", handlers.GetMe(useCases.UserUseCase))
		api.Handle("user", handlers.GetUserByID(useCases.UserUseCase))
	}
}
