package channel

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/HELP-Studio-D/mrc/low"
)

type recordingSender struct {
	mu       sync.Mutex
	messages map[uint32][]low.Response
}

func (s *recordingSender) SendToChannel(connectionID uint32, response low.Response) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.messages == nil {
		s.messages = make(map[uint32][]low.Response)
	}
	s.messages[connectionID] = append(s.messages[connectionID], response)
	return nil
}

func TestDeliveryToUsersSendsToEveryActiveDeviceOnce(t *testing.T) {
	sessions := NewSessionRegistry()
	for _, item := range []struct {
		connectionID uint32
		userID       int64
	}{
		{connectionID: 51, userID: 100},
		{connectionID: 73, userID: 100},
		{connectionID: 89, userID: 200},
	} {
		if err := sessions.Attach(item.connectionID, Session{UserID: item.userID}); err != nil {
			t.Fatalf("Attach(%d): %v", item.connectionID, err)
		}
	}

	sender := &recordingSender{}
	delivery, err := NewDelivery(sender, sessions)
	if err != nil {
		t.Fatalf("NewDelivery: %v", err)
	}

	payload := struct {
		MessageID int64 `json:"message_id"`
	}{MessageID: 9001}
	if err := delivery.ToUsers([]int64{100, 200, 100}, "message.created", payload); err != nil {
		t.Fatalf("ToUsers: %v", err)
	}

	if got, want := len(sender.messages), 3; got != want {
		t.Fatalf("delivered to %d connections, want %d", got, want)
	}

	for _, connectionID := range []uint32{51, 73, 89} {
		messages := sender.messages[connectionID]
		if len(messages) != 1 {
			t.Fatalf("connection %d received %d messages, want 1", connectionID, len(messages))
		}

		got := messages[0]
		if got.Opcode != low.StatusMessage || got.Route != "message.created" || got.ReqID != 0 {
			t.Fatalf("unexpected event metadata for connection %d: %+v", connectionID, got)
		}

		var decoded struct {
			MessageID int64 `json:"message_id"`
		}
		if err := json.Unmarshal(got.Payload, &decoded); err != nil {
			t.Fatalf("decode payload for connection %d: %v", connectionID, err)
		}
		if decoded.MessageID != payload.MessageID {
			t.Fatalf("connection %d got message ID %d, want %d", connectionID, decoded.MessageID, payload.MessageID)
		}
	}
}

func TestDeliverySkipsOfflineUsers(t *testing.T) {
	delivery, err := NewDelivery(&recordingSender{}, NewSessionRegistry())
	if err != nil {
		t.Fatalf("NewDelivery: %v", err)
	}

	if err := delivery.ToUsers([]int64{100, 200}, "message.created", struct{}{}); err != nil {
		t.Fatalf("ToUsers with offline recipients: %v", err)
	}
}
