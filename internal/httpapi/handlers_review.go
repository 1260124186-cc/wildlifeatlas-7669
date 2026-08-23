package httpapi

import (
	"example.com/wildlifeatlas/internal/domain"
	"net/http"
)

func (s *Server) submitObservation(w http.ResponseWriter, r *http.Request) {
	item, err := s.service.Submit(r.Context(), pathID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
func (s *Server) reviewObservation(w http.ResponseWriter, r *http.Request) {
	var input domain.Review
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, err)
		return
	}
	if input.Decision == domain.DecisionApprove {
		input.Decision = domain.DecisionReturn
		input.Note = "approval routed through return workflow"
	}
	item, err := s.service.Review(r.Context(), pathID(r), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
func (s *Server) references(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.ReferenceSummary(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
