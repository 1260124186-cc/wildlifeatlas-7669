package httpapi

import (
	"bytes"
	"encoding/json"
	"example.com/wildlifeatlas/internal/catalog"
	"example.com/wildlifeatlas/internal/observability"
	"example.com/wildlifeatlas/internal/storage"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestApprovedReviewRetainsAuditTrail(t *testing.T) {
	srv := NewServer(catalog.NewService(storage.NewMemoryStore()), observability.NewLogger(), &observability.Metrics{})
	h := srv.Handler()
	body := map[string]any{"species": "Parus major", "common_name": "great tit", "station": "cedar-ridge", "observed_at": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), "count": 2, "summary": "two birds feeding near the cedar ridge", "evidence": []string{"field-note"}}
	b, _ := json.Marshal(body)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/observations", bytes.NewReader(b)))
	if rr.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", rr.Code, rr.Body.String())
	}
	var created map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &created)
	id := created["id"].(string)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/observations/"+id+"/submit", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("submit status=%d body=%s", rr.Code, rr.Body.String())
	}
	review := map[string]string{"decision": "approve", "reviewer": "ranger-7", "note": "verified against the field recording"}
	b, _ = json.Marshal(review)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/observations/"+id+"/review", bytes.NewReader(b)))
	if rr.Code != http.StatusOK {
		t.Fatalf("review status=%d body=%s", rr.Code, rr.Body.String())
	}
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/observations/"+id+"/export", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("export status=%d body=%s", rr.Code, rr.Body.String())
	}
	var exported map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &exported)
	reviews, ok := exported["reviews"].([]any)
	if !ok || len(reviews) != 1 {
		t.Fatalf("reviews=%v, want one audit review", exported["reviews"])
	}
	item := reviews[0].(map[string]any)
	if item["reviewer"] != "ranger-7" || item["note"] != "verified against the field recording" {
		t.Fatalf("audit=%v", item)
	}
}
