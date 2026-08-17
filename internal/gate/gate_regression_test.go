package gate_test

import (
	"sync"
	"testing"
	"time"

	"example.com/condsignal/internal/gate"
)

// TestSetReadyNotifiesAllWaiters guards against the original bug where
// SetReady flipped the flag but never notified the cond, leaving every
// waiter blocked in WaitReady forever. A gate opens once for everyone,
// so Broadcast must release ALL concurrent waiters.
func TestSetReadyNotifiesAllWaiters(t *testing.T) {
	g := gate.New()

	const waiters = 5
	done := make(chan struct{}, waiters)
	var wg sync.WaitGroup
	wg.Add(waiters)
	for i := 0; i < waiters; i++ {
		go func() {
			defer wg.Done()
			g.WaitReady()
			done <- struct{}{}
		}()
	}

	// Give the waiters time to settle into cond.Wait().
	time.Sleep(30 * time.Millisecond)
	g.SetReady()

	// Every waiter must be released; a single Signal would leave the
	// rest stuck and trip this loop.
	for i := 0; i < waiters; i++ {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("waiter %d stuck: SetReady did not notify all waiters", i)
		}
	}
	wg.Wait()
}

// TestWaitReadyAfterReady does not block when the gate is already open.
// This pins the non-waiting fast path so a future change to the wait
// predicate can't silently regress it.
func TestWaitReadyAfterReady(t *testing.T) {
	g := gate.New()
	g.SetReady()

	done := make(chan struct{})
	go func() {
		g.WaitReady()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("WaitReady blocked even though ready was already set")
	}
}
