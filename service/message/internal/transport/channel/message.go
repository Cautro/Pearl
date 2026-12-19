package channel

type SendMessageCommand struct {
	ChatID  int64  `json:"chat_id"`
	Content string `json:"content"`
	ReplyID *int64 `json:"reply_id,omitempty"`
}
