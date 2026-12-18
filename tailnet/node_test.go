package tailnet

import (
	"context"
	"testing"
)

func TestStateNotifications(t *testing.T) {
	count := 0
	n := &Node{changed: make(chan struct{}), done: make(chan struct{}), notify: func() { count++ }}
	n.set(Status{Phase: "signIn"})
	n.set(Status{Phase: "signIn"})
	if count != 1 {
		t.Fatal("duplicate notifications")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if n.WaitStatus(ctx, "").Phase != "signIn" {
		t.Fatal("cancel lost last phase")
	}
	n.set(Status{Phase: "connected"})
	if n.WaitStatus(context.Background(), "signIn").Phase != "connected" || count != 2 {
		t.Fatal("lost transition")
	}
}
