package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenRepositoryRejectsMalformedSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "observations.json")
	if err := os.WriteFile(path, []byte(`{"observations":`), 0600); err != nil {
		t.Fatal(err)
	}
	store := OpenRepository(context.Background(), path)
	if err := ValidateRepository(context.Background(), store); err == nil {
		t.Fatal("malformed snapshot was treated as a ready repository")
	}
}
