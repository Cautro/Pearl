package router

import (
	"errors"
	"fmt"
	"log/slog"

	"mmk/service/message/internal/config"
	"mmk/service/message/internal/features/chat"
	"mmk/service/message/internal/features/contact"
	"mmk/service/message/internal/features/message"
	"mmk/service/message/internal/transport/channel"
	"mmk/service/message/internal/transport/handlers"

	"github.com/HELP-Studio-D/mrc"
)

type ChannelAuthenticator interface {
	Authenticate(req *mrc.Request) (*mrc.Claims, int64, error)
}

type Dependencies struct {
	ChatUseCase    *chat.ChatUseCase
	MessageUseCase *message.MessageUseCase
	ContactUseCase *contact.ContactUseCase

	Sessions  *channel.SessionRegistry
	WorkerPool *channel.WorkerPool
	Delivery   *channel.Delivery

	ChannelAuth ChannelAuthenticator

	Config config.Config
}

func RegisterRoutes(engine *mrc.Engine, deps *Dependencies, authMiddleware mrc.HandlerFunc) error {
	if err := validateDependencies(engine, deps, authMiddleware); err != nil {
		return err
	}

	api := engine.Group("api", authMiddleware)

	registerChatRoutes(api, deps)
	registerMessageRoutes(api, deps)
	registerContactRoutes(api, deps)

	registerChannelRoutes(engine, deps)

	return nil
}

func registerChatRoutes(api *mrc.RouterGroup, deps *Dependencies) {
	routes := api.Group("chat")

	routes.Handle("direct.create", handlers.NewDirectChat(deps.ChatUseCase))
	routes.Handle("group.create", handlers.NewGroupChat(deps.ChatUseCase))
	routes.Handle("list", handlers.GetChatsByUserID(deps.ChatUseCase))
	routes.Handle("delete", handlers.DeleteChat(deps.ChatUseCase))
}

func registerMessageRoutes(api *mrc.RouterGroup, deps *Dependencies) {
	routes := api.Group("message")

	routes.Handle("edit", handlers.EditMessage(
		deps.MessageUseCase,
		deps.ChatUseCase,
		deps.Delivery,
		deps.Config,
	))
	routes.Handle("delete", handlers.DeleteMessage(
		deps.MessageUseCase,
		deps.ChatUseCase,
		deps.Delivery,
		deps.Config,
	))
	routes.Handle("history", handlers.GetMessagesByChatID(deps.MessageUseCase))
}

func registerContactRoutes(api *mrc.RouterGroup, deps *Dependencies) {
	routes := api.Group("contact")

	routes.Handle("add", handlers.AddContact(deps.ContactUseCase))
	routes.Handle("list", handlers.GetContactsByUserID(deps.ContactUseCase))
	routes.Handle("get", handlers.GetContact(deps.ContactUseCase))
	routes.Handle("name.update", handlers.UpdateContactName(deps.ContactUseCase))
	routes.Handle("delete", handlers.DeleteContact(deps.ContactUseCase))
}

func registerChannelRoutes(engine *mrc.Engine, deps *Dependencies) {
	engine.HandleChannel("chat.message.send", handlers.NewMessage(deps.Sessions, deps.WorkerPool))

	registerChannelLifecycle(engine, deps)
}

func registerChannelLifecycle(engine *mrc.Engine, deps *Dependencies) {
	engine.OnChannelConnect(func(c *mrc.ChannelConnectionContext) {
		if c == nil || c.Request == nil {
			return
		}

		_, userID, err := deps.ChannelAuth.Authenticate(c.Request)
		if err != nil {
			slog.Warn(
				"channel authentication failed",
				"connection_id", c.ConnectionID,
				"error", err,
			)
			return
		}

		if err := deps.Sessions.Attach(
			c.ConnectionID,
			channel.Session{
				UserID: userID,
			},
		); err != nil {
			slog.Error(
				"attach channel session",
				"connection_id", c.ConnectionID,
				"user_id", userID,
				"error", err,
			)
		}
	})

	engine.OnChannelDisconnect(func(c *mrc.ChannelConnectionContext) {
		if c == nil {
			return
		}

		deps.Sessions.Detach(c.ConnectionID)
	})
}

var _ ChannelAuthenticator = (*channelAuthenticatorContract)(nil)
type channelAuthenticatorContract struct{}

func (*channelAuthenticatorContract) Authenticate(*mrc.Request) (*mrc.Claims, int64, error) {
	return nil, 0, fmt.Errorf("not implemented")
}

func validateDependencies(engine *mrc.Engine, deps *Dependencies, authMiddleware mrc.HandlerFunc) error {
	if engine == nil {
		return errors.New("router: engine is required")
	}

	if deps == nil {
		return errors.New("router: dependencies are required")
	}

	if authMiddleware == nil {
		return errors.New("router: auth middleware is required")
	}

	if deps.ChatUseCase == nil {
		return errors.New("router: chat use case is required")
	}

	if deps.MessageUseCase == nil {
		return errors.New("router: message use case is required")
	}

	if deps.ContactUseCase == nil {
		return errors.New("router: contact use case is required")
	}

	if deps.Sessions == nil {
		return errors.New("router: session registry is required")
	}

	if deps.WorkerPool == nil {
		return errors.New("router: worker pool is required")
	}

	if deps.Delivery == nil {
		return errors.New("router: channel delivery is required")
	}

	if deps.ChannelAuth == nil {
		return errors.New("router: channel authenticator is required")
	}

	return nil
}