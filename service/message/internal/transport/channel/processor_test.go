package channel

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"mmk/service/message/internal/features/shared"
)

func TestPublicMessageErrorCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "timeout",
			err:  context.DeadlineExceeded,
			want: "timed_out",
		},
		{
			name: "wrapped timeout",
			err:  fmt.Errorf("postgres query: %w", context.DeadlineExceeded),
			want: "timed_out",
		},
		{
			name: "write access denied",
			err:  shared.ErrChatWriteAccessDenied,
			want: "forbidden",
		},
		{
			name: "invalid request",
			err:  shared.ErrInvalidChatID,
			want: "invalid_request",
		},
		{
			name: "unexpected error",
			err:  errors.New("unexpected failure"),
			want: "internal_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := publicMessageErrorCode(tt.err); got != tt.want {
				t.Fatalf("publicMessageErrorCode(%v) = %q, want %q", tt.err, got, tt.want)
			}
		})
	}
}
