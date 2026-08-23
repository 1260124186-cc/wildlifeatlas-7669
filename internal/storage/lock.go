package storage

import "sync"

type gate struct{ mu sync.RWMutex }

func lockedRead[T any](g *gate, fn func() T) T   { g.mu.RLock(); defer g.mu.RUnlock(); return fn() }
func lockedWrite(g *gate, fn func() error) error { g.mu.Lock(); defer g.mu.Unlock(); return fn() }
