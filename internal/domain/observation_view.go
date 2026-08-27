package domain

import "time"

type ObservationView struct {
	ID            string `json:"id"`
	Species       string `json:"species"`
	Station       string `json:"station"`
	Status        Status `json:"status"`
	AgeHours      int    `json:"age_hours"`
	EvidenceCount int    `json:"evidence_count"`
}

func ViewOf(item Observation, now time.Time) ObservationView {
	age := int(now.Sub(item.ObservedAt).Hours())
	if age < 0 {
		age = 0
	}
	return ObservationView{ID: item.ID, Species: item.Species, Station: item.Station, Status: item.Status, AgeHours: age, EvidenceCount: len(item.Evidence)}
}
func ViewsOf(items []Observation, now time.Time) []ObservationView {
	out := make([]ObservationView, 0, len(items))
	for _, item := range items {
		out = append(out, ViewOf(item, now))
	}
	return out
}
func (v ObservationView) Published() bool   { return v.Status == StatusPublished }
func (v ObservationView) HasEvidence() bool { return v.EvidenceCount > 0 }
func (v ObservationView) AgeBucket() string {
	switch {
	case v.AgeHours < 24:
		return "recent"
	case v.AgeHours < 24*7:
		return "week"
	default:
		return "archive"
	}
}
func (v ObservationView) IsCurrent(now time.Time) bool {
	return now.Sub(now.Add(-time.Duration(v.AgeHours)*time.Hour)) >= 0
}
func (v ObservationView) Key() string       { return v.Species + ":" + v.Station + ":" + v.ID }
func (v ObservationView) Summary() string   { return v.Species + " at " + v.Station }
func (v ObservationView) NeedsReview() bool { return v.Status == StatusPending }
func (v ObservationView) IsDraft() bool     { return v.Status == StatusDraft }
func (v ObservationView) IsArchived() bool  { return v.AgeHours >= 24*30 }
func (v ObservationView) CountLabel() string {
	if v.EvidenceCount == 1 {
		return "single-evidence"
	}
	if v.EvidenceCount > 1 {
		return "multi-evidence"
	}
	return "no-evidence"
}
func (v ObservationView) StatusLabel() string { return StatusLabel(v.Status) }
func (v ObservationView) Comparable(other ObservationView) bool {
	return v.Species == other.Species && v.Station == other.Station
}
func (v ObservationView) WithStatus(status Status) ObservationView { v.Status = status; return v }
func (v ObservationView) WithAge(hours int) ObservationView {
	if hours < 0 {
		hours = 0
	}
	v.AgeHours = hours
	return v
}
func (v ObservationView) PublicKey() string      { return v.Species + "/" + v.Station }
func (v ObservationView) RequiresEvidence() bool { return v.EvidenceCount == 0 }
func (v ObservationView) HasStation() bool       { return v.Station != "" }
