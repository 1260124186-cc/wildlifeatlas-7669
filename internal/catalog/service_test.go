package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"example.com/wildlifeatlas/internal/storage"
	"testing"
	"time"
)

func validInput() domain.Observation {
	return domain.Observation{Species: "Corvus corone", CommonName: "乌鸦", Station: "north-meadow", ObservedAt: time.Now().Add(-time.Hour), Count: 2, Summary: "Three birds feeding near trees", Evidence: []string{"photo-1"}}
}
func TestLifecycle(t *testing.T) {
	s := NewService(storage.NewMemoryStore())
	o, err := s.Create(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	o, err = s.Submit(context.Background(), o.ID)
	if err != nil || o.Status != domain.StatusPending {
		t.Fatalf("submit %v %s", err, o.Status)
	}
	o, err = s.Review(context.Background(), o.ID, domain.Review{Decision: domain.DecisionApprove, Reviewer: "reviewer"})
	if err != nil || o.Status != domain.StatusPublished {
		t.Fatalf("review %v %s", err, o.Status)
	}
}
func TestSearchDefaultsToPublished(t *testing.T) {
	s := NewService(storage.NewMemoryStore())
	_, _ = s.Create(context.Background(), validInput())
	items, err := s.PublicSearch(context.Background(), domain.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("got %d", len(items))
	}
}
