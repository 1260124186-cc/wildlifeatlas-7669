package catalog

import (
    "context"
    "example.com/wildlifeatlas/internal/domain"
    "example.com/wildlifeatlas/internal/storage"
    "testing"
    "time"
)

func TestRejectedReviewDoesNotPersistPartialTransition(t *testing.T) {
    service := NewService(storage.NewMemoryStore())
    item, err := service.Create(context.Background(), domain.Observation{Species:"Corvus corone", CommonName:"乌鸦", Station:"north-meadow", ObservedAt:time.Now().Add(-time.Hour), Count:2, Summary:"A valid observation for review validation", Evidence:[]string{"field-note"}})
    if err != nil { t.Fatal(err) }
    item, err = service.Submit(context.Background(), item.ID)
    if err != nil { t.Fatal(err) }
    if _, err = service.Review(context.Background(), item.ID, domain.Review{Decision:domain.DecisionApprove}); err == nil { t.Fatal("expected invalid reviewer") }
    stored, err := service.Get(context.Background(), item.ID)
    if err != nil { t.Fatal(err) }
    if stored.Status != domain.StatusPending || len(stored.Reviews) != 0 { t.Fatalf("partial review persisted: %+v", stored) }
}
