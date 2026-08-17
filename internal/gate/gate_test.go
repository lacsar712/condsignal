package gate_test

import (
	"testing"
	"time"
	"example.com/condsignal/internal/gate"
)

func TestSignal(t *testing.T) {
	g := gate.New()
	done := make(chan struct{})
	go func() {
		g.WaitReady()
		close(done)
	}()
	time.Sleep(30 * time.Millisecond)
	g.SetReady()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("waiter stuck")
	}
}
