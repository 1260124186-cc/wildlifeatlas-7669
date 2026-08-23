package httpapi

import (
	"example.com/wildlifeatlas/internal/domain"
	"net/http"
	"time"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s *Server) createObservation(w http.ResponseWriter, r *http.Request) {
	var input domain.Observation
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	item, err := s.service.Create(r.Context(), input)
	if err != nil {
		if item.ID != "" {
			writeJSON(w, http.StatusCreated, item)
			return
		}
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}
func (s *Server) searchObservations(w http.ResponseWriter, r *http.Request) {
	filter, err := parseFilter(r)
	if err != nil {
		writeError(w, err)
		return
	}
	items, err := s.service.PublicSearch(r.Context(), filter)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"observations": items, "total": len(items)})
}
func (s *Server) exportObservation(w http.ResponseWriter, r *http.Request) {
	data, err := s.service.ExportOne(r.Context(), pathID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
func parseTime(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	value, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, domain.Validation("invalid date")
	}
	return &value, nil
}
func parseFilter(r *http.Request) (domain.Filter, error) {
	q := r.URL.Query()
	status, err := domain.ParseStatus(q.Get("status"))
	if err != nil {
		return domain.Filter{}, err
	}
	from, err := parseTime(q.Get("from"))
	if err != nil {
		return domain.Filter{}, err
	}
	to, err := parseTime(q.Get("to"))
	if err != nil {
		return domain.Filter{}, err
	}
	return domain.Filter{Species: q.Get("species"), Station: q.Get("station"), Status: status, From: from, To: to, Query: q.Get("q")}, nil
}
