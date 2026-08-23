package domain

import "time"

type ObservationRules struct {
	FutureSkew      time.Duration
	MinSummary      int
	RequireEvidence bool
}

func DefaultObservationRules() ObservationRules {
	return ObservationRules{FutureSkew: 5 * time.Minute, MinSummary: 12, RequireEvidence: true}
}
func (r ObservationRules) Validate(o Observation, now time.Time) error {
	if o.ObservedAt.After(now.Add(r.FutureSkew)) {
		return Validation("observed_at is in the future")
	}
	if len([]rune(o.Summary)) < r.MinSummary {
		return Validation("summary is too short")
	}
	if r.RequireEvidence && len(o.Evidence) == 0 {
		return Validation("evidence is required")
	}
	return nil
}
func (r ObservationRules) AcceptsCount(count int) bool { return count > 0 && count < 100000 }
func (r ObservationRules) AcceptsStatus(status Status) bool {
	for _, allowed := range AllStatuses() {
		if status == allowed {
			return true
		}
	}
	return false
}
