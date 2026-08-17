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
	g.cond.Signal()
	g.mu.Unlock()
}
