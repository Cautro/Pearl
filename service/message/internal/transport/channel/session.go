package channel

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var ErrInvalidSession = errors.New("invalid channel session")

// Session describes an authenticated application user attached to one MMA
// connection. ConnectionID is transport state and must not be persisted.
type Session struct {
	UserID      int64
	ConnectedAt time.Time
	LastSeenAt  time.Time
}

// SessionRegistry maintains both directions of the user/connection mapping.
// A user can have several active connections (for example, desktop and phone).
type SessionRegistry struct {
	mu sync.RWMutex

	byConnection map[uint32]Session
	byUser       map[int64]map[uint32]struct{}
}

func NewSessionRegistry() *SessionRegistry {
	return &SessionRegistry{
		byConnection: make(map[uint32]Session),
		byUser:       make(map[int64]map[uint32]struct{}),
	}
}

// Attach associates an already-authenticated user with a channel connection.
// Reattaching an existing ConnectionID first removes its previous association.
func (r *SessionRegistry) Attach(connectionID uint32, session Session) error {
	if r == nil || connectionID == 0 || session.UserID <= 0 {
		return ErrInvalidSession
	}

	now := time.Now()
	if session.ConnectedAt.IsZero() {
		session.ConnectedAt = now
	}
	if session.LastSeenAt.IsZero() {
		session.LastSeenAt = now
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if previous, exists := r.byConnection[connectionID]; exists {
		r.removeUserConnection(previous.UserID, connectionID)
	}

	r.byConnection[connectionID] = session
	connections := r.byUser[session.UserID]
	if connections == nil {
		connections = make(map[uint32]struct{})
		r.byUser[session.UserID] = connections
	}
	connections[connectionID] = struct{}{}

	return nil
}

func (r *SessionRegistry) Get(connectionID uint32) (Session, bool) {
	if r == nil || connectionID == 0 {
		return Session{}, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	session, exists := r.byConnection[connectionID]
	return session, exists
}

// Touch updates LastSeenAt for an existing connection.
func (r *SessionRegistry) Touch(connectionID uint32, at time.Time) bool {
	if r == nil || connectionID == 0 {
		return false
	}
	if at.IsZero() {
		at = time.Now()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	session, exists := r.byConnection[connectionID]
	if !exists {
		return false
	}
	session.LastSeenAt = at
	r.byConnection[connectionID] = session
	return true
}

func (r *SessionRegistry) Detach(connectionID uint32) {
	if r == nil || connectionID == 0 {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	session, exists := r.byConnection[connectionID]
	if !exists {
		return
	}

	delete(r.byConnection, connectionID)
	r.removeUserConnection(session.UserID, connectionID)
}

func (r *SessionRegistry) Connections(userID int64) []uint32 {
	if r == nil || userID <= 0 {
		return nil
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	connections := r.byUser[userID]
	result := make([]uint32, 0, len(connections))
	for connectionID := range connections {
		result = append(result, connectionID)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func (r *SessionRegistry) ConnectionsForUsers(userIDs []int64) []uint32 {
	if r == nil || len(userIDs) == 0 {
		return nil
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	seen := make(map[uint32]struct{})
	for _, userID := range userIDs {
		for connectionID := range r.byUser[userID] {
			seen[connectionID] = struct{}{}
		}
	}

	result := make([]uint32, 0, len(seen))
	for connectionID := range seen {
		result = append(result, connectionID)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func (r *SessionRegistry) removeUserConnection(userID int64, connectionID uint32) {
	connections := r.byUser[userID]
	delete(connections, connectionID)
	if len(connections) == 0 {
		delete(r.byUser, userID)
	}
}
