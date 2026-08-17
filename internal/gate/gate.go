package gate

import "sync"

type Gate struct {
	mu sync.Mutex
	cond *sync.Cond
	ready bool
}

func New() *Gate {
	g := &Gate{}
	g.cond = sync.NewCond(&g.mu)
	return g
}

func (g *Gate) WaitReady() {
	g.mu.Lock()
	for !g.ready {
		g.cond.Wait()
	}
	g.mu.Unlock()
}

func (g *Gate) SetReady() {
	g.mu.Lock()
	g.ready = true
	// Wake every waiter blocked in WaitReady(). Broadcast (not Signal) so
	// that all current waiters are released, since a gate opens once for
	// everyone. Signaling while holding the lock is correct and lets the
	// woken waiters re-check the predicate under the lock.
	g.cond.Broadcast()
	g.mu.Unlock()
}
