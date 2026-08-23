package httpapi

import "net/http"

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("POST /observations", s.createObservation)
	s.mux.HandleFunc("GET /observations", s.searchObservations)
	s.mux.HandleFunc("GET /observations/{id}/export", s.exportObservation)
	s.mux.HandleFunc("POST /observations/{id}/submit", s.submitObservation)
	s.mux.HandleFunc("POST /observations/{id}/review", s.reviewObservation)
	s.mux.HandleFunc("GET /collections/export", s.exportCollection)
	s.mux.HandleFunc("GET /references", s.references)
}
func pathID(r *http.Request) string { return r.PathValue("id") }
