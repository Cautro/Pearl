package channel

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/HELP-Studio-D/mrc/low"
)

type ChannelSender interface {
	SendToChannel(connectionID uint32, message low.Response) error
}

type Delivery struct {
	sender   ChannelSender
	sessions *SessionRegistry
}

func NewDelivery(sender ChannelSender, sessions *SessionRegistry) (*Delivery, error) {
	if sender == nil {
		return nil, errors.New("channel sender is required")
	}
	if sessions == nil {
		return nil, errors.New("session registry is required")
	}

	return &Delivery{
		sender:   sender,
		sessions: sessions,
	}, nil
}

func (d *Delivery) ToConnection(connectionID uint32, reqID uint32, route string, value any) error {
	if d == nil || d.sender == nil {
		return errors.New("channel delivery is not initialized")
	}
	if connectionID == 0 || route == "" {
		return errors.New("invalid channel delivery target or route")
	}

	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal channel event %q: %w", route, err)
	}

	return d.sender.SendToChannel(connectionID, low.Response{
		Opcode:  low.StatusMessage,
		ReqID:   reqID,
		Route:   route,
		Payload: payload,
	})
}

func (d *Delivery) ToUsers(userIDs []int64, route string, value any) error {
	if d == nil || d.sessions == nil || d.sender == nil {
		return errors.New("channel delivery is not initialized")
	}
	if route == "" {
		return errors.New("channel event route is required")
	}

	connectionIDs := d.sessions.ConnectionsForUsers(userIDs)
	if len(connectionIDs) == 0 {
		return nil
	}

	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal channel event %q: %w", route, err)
	}

	var sendErrors []error
	for _, connectionID := range connectionIDs {
		err := d.sender.SendToChannel(connectionID, low.Response{
			Opcode:  low.StatusMessage,
			ReqID:   0,
			Route:   route,
			Payload: payload,
		})
		if err != nil {
			sendErrors = append(sendErrors, fmt.Errorf(
				"deliver %q to connection %d: %w",
				route,
				connectionID,
				err,
			))
		}
	}

	return errors.Join(sendErrors...)
}
