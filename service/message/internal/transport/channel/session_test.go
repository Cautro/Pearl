package channel

import (
	"reflect"
	"testing"
)

func TestSessionRegistryTracksMultipleConnections(t *testing.T) {
	registry := NewSessionRegistry()

	if err := registry.Attach(51, Session{UserID: 100}); err != nil {
		t.Fatalf("Attach(51): %v", err)
	}
	if err := registry.Attach(73, Session{UserID: 100}); err != nil {
		t.Fatalf("Attach(73): %v", err)
	}
	if err := registry.Attach(89, Session{UserID: 200}); err != nil {
		t.Fatalf("Attach(89): %v", err)
	}

	if got, want := registry.Connections(100), []uint32{51, 73}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Connections(100) = %v, want %v", got, want)
	}
	if got, want := registry.ConnectionsForUsers([]int64{100, 200, 100}), []uint32{51, 73, 89}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ConnectionsForUsers = %v, want %v", got, want)
	}

	registry.Detach(51)
	if got, want := registry.Connections(100), []uint32{73}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Connections(100) after Detach = %v, want %v", got, want)
	}
}
