package catalog

import (
	"context"
	"example.com/wildlifeatlas/internal/domain"
	"example.com/wildlifeatlas/internal/storage"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCreatePropagatesJSONPersistenceFailure(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	service := NewService(storage.NewJSONStore(filepath.Join(blocked, "observations.json")))
	item, err := service.Create(context.Background(), domain.Observation{Species: "Corvus corone", CommonName: "乌鸦", Station: "north-meadow", ObservedAt: time.Now().Add(-time.Hour), Count: 2, Summary: "Persistence failures must reach callers", Evidence: []string{"field-note"}})
	if err == nil {
		t.Fatalf("create returned success for an unpersisted item: %+v", item)
	}
	if item.ID != "" {
		t.Fatalf("failed create returned a committed-looking item: %+v", item)
	}
}
