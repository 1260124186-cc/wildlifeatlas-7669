package domain

import "time"

type TimeWindow struct {
	Start time.Time
	End   time.Time
}

func (w TimeWindow) Valid() bool {
	return !w.Start.IsZero() && !w.End.IsZero() && !w.End.Before(w.Start)
}
func (w TimeWindow) Contains(value time.Time) bool {
	return w.Valid() && !value.Before(w.Start) && !value.After(w.End)
}
func (w TimeWindow) Duration() time.Duration {
	if !w.Valid() {
		return 0
	}
	return w.End.Sub(w.Start)
}
