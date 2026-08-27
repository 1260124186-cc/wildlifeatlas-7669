package main

import (
	"os"
	"path/filepath"
	"testing"

	"example.com/wildlifeatlas/internal/observability"
)

func TestCLIStartupRejectsCorruptJSONSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "observations.json")
	if err := os.WriteFile(path, []byte(`{"observations":`), 0600); err != nil {
		t.Fatal(err)
	}
	server, err := buildServer([]string{"--addr", "127.0.0.1:0", "--data", path}, observability.NewLogger(), &observability.Metrics{})
	if err == nil {
		t.Fatalf("corrupt persistence file started a server at %q", server.Addr)
	}
}
