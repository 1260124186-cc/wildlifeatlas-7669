package domain

import (
	"testing"
	"time"
)

func TestObservationValidate(t *testing.T) {
	base := Observation{Species: "Corvus corone", CommonName: "乌鸦", Station: "north-meadow", ObservedAt: time.Now(), Count: 2, Summary: "Three birds feeding", Evidence: []string{"note"}, Status: StatusDraft}
	if err := base.Validate(time.Now()); err != nil {
		t.Fatal(err)
	}
	base.Count = 0
	if err := base.Validate(time.Now()); err == nil {
		t.Fatal("expected count validation")
	}
}
func TestReviewTransition(t *testing.T) {
	o := Observation{Status: StatusPending}
	updated, err := o.ApplyReview(Review{Decision: DecisionApprove, Reviewer: "r"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != StatusPublished {
		t.Fatalf("status=%s", updated.Status)
	}
}
