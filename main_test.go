package main

import (
	"testing"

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
