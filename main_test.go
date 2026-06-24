package main

import (
	"testing"
	"time"

	socketio "github.com/zishang520/socket.io/v2/socket"
)

func TestContainsRoom(t *testing.T) {
	rooms := []socketio.Room{"room-a", "room-b"}
	if !containsRoom(rooms, "room-a") {
		t.Fatalf("expected room to be found")
	}
	if containsRoom(rooms, "room-c") {
		t.Fatalf("expected room to be absent")
	}
}

func TestDedupeSocketIDs(t *testing.T) {
	input := []socketio.SocketId{"u1", "u1", "u2", "u2", "u3"}
	got := dedupeSocketIDs(input)
	want := []socketio.SocketId{"u1", "u2", "u3"}
	if len(got) != len(want) {
		t.Fatalf("unexpected length: got %d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("unexpected id at %d: got %q want %q", i, got[i], want[i])
		}
	}
}

func TestSetupSocketIOEnablesConnectionStateRecovery(t *testing.T) {
	ioo := setupSocketIO()
	recovery := ioo.Opts().GetRawConnectionStateRecovery()
	if recovery == nil {
		t.Fatalf("expected connection state recovery to be enabled")
	}

	wantMaxDisconnectionDuration := int64(30 * time.Minute / time.Millisecond)
	if got := recovery.MaxDisconnectionDuration(); got != wantMaxDisconnectionDuration {
		t.Fatalf("unexpected max disconnection duration: got %d want %d", got, wantMaxDisconnectionDuration)
	}
}
