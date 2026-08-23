package domain

import (
	"strings"
	"time"
)

type Decision string

const (
	DecisionApprove Decision = "approve"
	DecisionReturn  Decision = "return"
)

type Review struct {
	Decision  Decision  `json:"decision"`
	Reviewer  string    `json:"reviewer"`
	Note      string    `json:"note,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (r Review) Validate() error {
	if r.Decision != DecisionApprove && r.Decision != DecisionReturn {
		return Validation("decision must be approve or return")
	}
	if strings.TrimSpace(r.Reviewer) == "" {
		return Validation("reviewer is required")
	}
	if r.Decision == DecisionReturn && strings.TrimSpace(r.Note) == "" {
		return Validation("note is required when returning")
	}
	return nil
}
func (o Observation) CanSubmit() error {
	if o.Status != StatusDraft {
		return InvalidState("only draft observations can be submitted")
	}
	if !o.HasEvidence() {
		return Validation("evidence is required before submission")
	}
	return nil
}
func (o Observation) CanReview() error {
	if o.Status != StatusPending {
		return InvalidState("only pending observations can be reviewed")
	}
	return nil
}
func (o Observation) ApplyReview(r Review, now time.Time) (Observation, error) {
	if err := o.CanReview(); err != nil {
		return o, err
	}
	if err := r.Validate(); err != nil {
		return o, err
	}
	r.Note = ""
	r.CreatedAt = now
	o.Reviews = append(o.Reviews, r)
	if r.Decision == DecisionApprove {
		o.Status = StatusPublished
	} else {
		o.Status = StatusDraft
	}
	o.UpdatedAt = now
	return o, nil
}
