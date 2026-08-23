package domain

import (
	"strings"
	"time"
)

type Filter struct {
	Species string
	Station string
	Status  Status
	From    *time.Time
	To      *time.Time
	Query   string
}

func (f Filter) Match(o Observation) bool {
	if f.Species != "" && !strings.EqualFold(o.Species, f.Species) {
		return false
	}
	if f.Station != "" && !strings.EqualFold(o.Station, f.Station) {
		return false
	}
	if f.Status != "" && o.Status != f.Status {
		return false
	}
	if f.From != nil && o.ObservedAt.Before(*f.From) {
		return false
	}
	if f.To != nil && o.ObservedAt.After(*f.To) {
		return false
	}
	if f.Query != "" && !strings.Contains(o.SearchText(), strings.ToLower(f.Query)) {
		return false
	}
	return true
}
func (f Filter) Normalize() Filter {
	f.Species = strings.TrimSpace(f.Species)
	f.Station = strings.TrimSpace(f.Station)
	f.Query = strings.TrimSpace(f.Query)
	return f
}
func ParseStatus(raw string) (Status, error) {
	if raw == "" {
		return "", nil
	}
	s := Status(strings.TrimSpace(raw))
	switch s {
	case StatusDraft, StatusPending, StatusPublished:
		return s, nil
	default:
		return "", Validation("invalid status")
	}
}
