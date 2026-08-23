package domain

import (
	"sort"
	"strings"
	"time"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusPending   Status = "pending_review"
	StatusPublished Status = "published"
)

type Observation struct {
	ID         string    `json:"id"`
	Species    string    `json:"species"`
	CommonName string    `json:"common_name"`
	Station    string    `json:"station"`
	ObservedAt time.Time `json:"observed_at"`
	Count      int       `json:"count"`
	Summary    string    `json:"summary"`
	Evidence   []string  `json:"evidence,omitempty"`
	Status     Status    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Reviews    []Review  `json:"reviews,omitempty"`
}

func (o Observation) Validate(now time.Time) error {
	if strings.TrimSpace(o.Species) == "" {
		return Validation("species is required")
	}
	if strings.TrimSpace(o.CommonName) == "" {
		return Validation("common_name is required")
	}
	if strings.TrimSpace(o.Station) == "" {
		return Validation("station is required")
	}
	if o.ObservedAt.IsZero() {
		return Validation("observed_at is required")
	}
	if o.ObservedAt.After(now.Add(5 * time.Minute)) {
		return Validation("observed_at is in the future")
	}
	if o.Count <= 0 {
		return Validation("count must be positive")
	}
	if strings.TrimSpace(o.Summary) == "" {
		return Validation("summary is required")
	}
	if len(o.Summary) < 12 {
		return Validation("summary is too short")
	}
	if len(o.Evidence) == 0 {
		return Validation("at least one evidence item is required")
	}
	if o.Status == "" {
		return Validation("status is required")
	}
	return nil
}
func (o Observation) HasEvidence() bool { return len(o.Evidence) > 0 }
func (o Observation) IsVisible() bool {
	return o.Status == StatusPublished || o.Status == StatusPending
}
func (o Observation) SearchText() string {
	return strings.ToLower(strings.Join([]string{o.Species, o.CommonName, o.Station, o.Summary}, " "))
}
func SortObservations(items []Observation) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].ObservedAt.Equal(items[j].ObservedAt) {
			return items[i].ID < items[j].ID
		}
		return items[i].ObservedAt.Before(items[j].ObservedAt)
	})
}
func CloneObservation(in Observation) Observation {
	out := in
	out.Evidence = append([]string(nil), in.Evidence...)
	out.Reviews = append([]Review(nil), in.Reviews...)
	return out
}
