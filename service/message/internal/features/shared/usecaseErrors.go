package shared

import "errors"

var (
	ErrContentIsRequired     error = errors.New("content is required")
	ErrInvalidReplyID        error = errors.New("invalid reply ID")
	ErrInvalidUserID         error = errors.New("invalid user ID")
	ErrInvalidChatID         error = errors.New("invalid chat ID")
	ErrInvalidMessageID      error = errors.New("invalid message ID")
	ErrInvalidCursor         error = errors.New("invalid message cursor")
	ErrInvalidLimit          error = errors.New("invalid message limit")
	ErrCannotAddSelf         error = errors.New("cannot add yourself to contacts")
	ErrInvalidContactName    error = errors.New("invalid contact display name")
	ErrChatWriteAccessDenied error = errors.New("chat write access denied")
	ErrChatReadAccessDenied  error = errors.New("Chat read access denied")
	ErrBadRequest            error = errors.New("Bad request")
)
