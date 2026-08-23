package observability

import "sync/atomic"

type Metrics struct {
	requests atomic.Uint64
	failures atomic.Uint64
}

func (m *Metrics) Request() { m.requests.Add(1) }
func (m *Metrics) Failure() { m.failures.Add(1) }
func (m *Metrics) Snapshot() map[string]uint64 {
	return map[string]uint64{"requests": m.requests.Load(), "failures": m.failures.Load()}
}
