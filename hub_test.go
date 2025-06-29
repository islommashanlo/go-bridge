package main

import (
	"testing"
	"time"
)

func TestHubBroadcast(t *testing.T) {
	hub := newHub()
	go hub.run()

	client := &Client{send: make(chan []byte, 1)}
	hub.register <- client
	// wait until client likely registered
	time.Sleep(10 * time.Millisecond)

	msg := []byte("ping")
	hub.broadcast <- msg

	select {
	case got := <-client.send:
		if string(got) != string(msg) {
			t.Fatalf("expected %s got %s", msg, got)
		}
	case <-time.After(time.Second):
		t.Fatalf("timeout waiting for broadcast")
	}
}
