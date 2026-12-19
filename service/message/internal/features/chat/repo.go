package chat

import "context"

type ChatRepository interface {
    NewDirectChat(ctx context.Context, creatorID int64, input CreateDirectChatDTO) (int64, error)
    NewGroupChat(ctx context.Context, creatorID int64, input CreateGroupChatDTO) (int64, error)
    GetChatsByUserID(ctx context.Context, userID int64) ([]Chat, error)
    DeleteChat(ctx context.Context, chatID, userID int64) error
    GetChatMember(ctx context.Context, chatID, userID int64) (*ChatMember, error)
    ListActiveMemberIDs(ctx context.Context, chatID int64) ([]int64, error)
}
