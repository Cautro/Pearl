package chat

import (
	"context"
	"errors"
	"strings"

	"mmk/service/message/internal/features/shared"
)

var (
	ErrCannotCreateChatWithSelf = errors.New("cannot create direct chat with yourself")
	ErrGroupTitleIsRequired     = errors.New("group title is required")
	ErrGroupMembersRequired     = errors.New("group must have at least one other member")
)

type ChatUseCase struct {
	repo        ChatRepository
	accessCache *ChatAccessCache
}

func NewUseCase(repo ChatRepository, accessCache *ChatAccessCache) *ChatUseCase {
	return &ChatUseCase{
		repo:        repo,
		accessCache: accessCache,
	}
}

func (uc *ChatUseCase) NewDirectChat(ctx context.Context, creatorID int64, input CreateDirectChatDTO) (int64, error) {
	if creatorID <= 0 || input.UserID <= 0 {
		return 0, shared.ErrInvalidUserID
	}

	if creatorID == input.UserID {
		return 0, ErrCannotCreateChatWithSelf
	}

	return uc.repo.NewDirectChat(ctx, creatorID, input)
}

func (uc *ChatUseCase) NewGroupChat(ctx context.Context, creatorID int64, input CreateGroupChatDTO) (int64, error) {
	if creatorID <= 0 {
		return 0, shared.ErrInvalidUserID
	}

	input.Title = strings.TrimSpace(input.Title)

	if input.Title == "" {
		return 0, ErrGroupTitleIsRequired
	}

	seen := make(map[int64]struct{}, len(input.MemberIDs))
	seen[creatorID] = struct{}{}

	members := make([]int64, 0, len(input.MemberIDs))

	for _, memberID := range input.MemberIDs {
		if memberID <= 0 {
			return 0, shared.ErrInvalidUserID
		}

		if _, exists := seen[memberID]; exists {
			continue
		}

		seen[memberID] = struct{}{}
		members = append(members, memberID)
	}

	if len(members) == 0 {
		return 0, ErrGroupMembersRequired
	}

	input.MemberIDs = members

	return uc.repo.NewGroupChat(ctx, creatorID, input)
}

func (uc *ChatUseCase) GetChatsByUserID(ctx context.Context, userID int64) ([]ChatDTO, error) {
	if userID <= 0 {
		return nil, shared.ErrInvalidUserID
	}

	chats, err := uc.repo.GetChatsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]ChatDTO, 0, len(chats))

	for _, chat := range chats {
		result = append(result, ChatDTO{
			ID:            chat.ID,
			Type:          chat.Type,
			Title:         chat.Title,
			CreatedBy:     chat.CreatedBy,
			CreatedAt:     chat.CreatedAt,
			LastMessageAt: chat.LastMessageAt,
		})
	}

	return result, nil
}

func (uc *ChatUseCase) DeleteChat(ctx context.Context, chatID, userID int64) error {
    if chatID <= 0 {
        return shared.ErrInvalidChatID
    }

    if userID <= 0 {
        return shared.ErrInvalidUserID
    }

    if err := uc.repo.DeleteChat(ctx, chatID, userID); err != nil {
        return err
    }

    uc.accessCache.InvalidateChat(chatID)

    return nil
}

func (u *ChatUseCase) IsActiveMember(ctx context.Context, chatID, userID int64) (bool, error) {
	access, err := u.accessCache.Get(ctx, chatID, userID)
	if err != nil {
		return false, err
	}

	return access.IsMember, nil
}

func (u *ChatUseCase) CheckWriteAccess(ctx context.Context, chatID, userID int64) error {
	access, err := u.accessCache.Get(ctx, chatID, userID)
	if err != nil {
		return err
	}

	if !access.IsMember || !access.CanWrite {
		return shared.ErrChatWriteAccessDenied
	}

	return nil
}

func (uc *ChatUseCase) ListActiveMemberIDs(ctx context.Context, chatID int64) ([]int64, error) {
	if chatID <= 0 {
		return nil, shared.ErrInvalidChatID
	}
	return uc.repo.ListActiveMemberIDs(ctx, chatID)
}

func (u *ChatUseCase) CheckReadAccess(ctx context.Context, chatID, userID int64) error {
    if chatID <= 0 {
        return shared.ErrInvalidChatID
    }

    if userID <= 0 {
        return shared.ErrInvalidUserID
    }

    access, err := u.accessCache.Get(ctx, chatID, userID)
    if err != nil {
        return err
    }

    if !access.IsMember || !access.CanRead {
        return shared.ErrChatReadAccessDenied
    }

    return nil
}