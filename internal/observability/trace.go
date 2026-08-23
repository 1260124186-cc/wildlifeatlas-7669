package observability

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

type traceKey struct{}
type Trace struct {
	ID        string
	StartedAt time.Time
}

var traceSequence atomic.Uint64

func StartTrace(ctx context.Context) (context.Context, Trace) {
	id := fmt.Sprintf("trace-%06d", traceSequence.Add(1))
	trace := Trace{ID: id, StartedAt: time.Now().UTC()}
	return context.WithValue(ctx, traceKey{}, trace), trace
}
func TraceFromContext(ctx context.Context) (Trace, bool) {
	value, ok := ctx.Value(traceKey{}).(Trace)
	return value, ok
}
func (t Trace) Age(now time.Time) time.Duration { return now.Sub(t.StartedAt) }
