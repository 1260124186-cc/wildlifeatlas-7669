package httpapi

import (
	"bytes"
	"encoding/json"
	"example.com/wildlifeatlas/internal/catalog"
	"example.com/wildlifeatlas/internal/observability"
	"example.com/wildlifeatlas/internal/storage"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCreateDoesNotClaimSuccessWhenPersistenceFails(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	dataPath := filepath.Join(blocked, "observations.json")
	service := catalog.NewService(storage.NewJSONStore(dataPath))
	handler := NewServer(service, observability.NewLogger(), &observability.Metrics{}).Handler()
	observed := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	body := `{"species":"Corvus corone","common_name":"乌鸦","station":"north-meadow","observed_at":"` + observed + `","count":2,"summary":"Persistent create must not claim success","evidence":["field-note"]}`
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/observations", bytes.NewBufferString(body)))
	if rec.Code == http.StatusCreated {
		t.Fatalf("create claimed success despite persistence failure: %s", rec.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	reloaded := storage.NewJSONStore(dataPath)
	if created.ID != "" {
		if _, err := reloaded.Get(t.Context(), created.ID); err == nil {
			t.Fatal("unpersisted observation survived restart")
		}
	}
}
