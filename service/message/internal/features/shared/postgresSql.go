package shared

import "errors"

var (
	ErrChatNotFound         error = errors.New("chat not found")
	ErrReplyNotAvailable    error = errors.New("reply message not found or belongs to another chat")
	ErrMessageConflict      error = errors.New("message conflict")
	ErrInvalidMessage       error = errors.New("invalid message")
	ErrContactNotFound      error = errors.New("contact not found")
	ErrContactAlreadyExists error = errors.New("contact already exists")
	ErrChatMemberNotFound   error = errors.New("chat member not found")
	ErrMessageNotEditable   error = errors.New("Message is not editable")
)
