package catalog

import (
	"example.com/wildlifeatlas/internal/domain"
	"strings"
	"time"
)

func (s *Service) Report(input domain.Observation) domain.ValidationReport {
	report := domain.NewValidationReport()
	if strings.TrimSpace(input.Species) == "" {
		report.Add("species", "required")
	}
	if strings.TrimSpace(input.Station) == "" {
		report.Add("station", "required")
	}
	if input.Count <= 0 {
		report.Add("count", "positive")
	}
	if input.ObservedAt.IsZero() {
		report.Add("observed_at", "required")
	} else if input.ObservedAt.After(s.now().Add(5 * time.Minute)) {
		report.Add("observed_at", "not in future")
	}
	if len(strings.TrimSpace(input.Summary)) < 12 {
		report.Add("summary", "too short")
	}
	if len(input.Evidence) == 0 {
		report.Add("evidence", "required")
	}
	return report
}
func (s *Service) ReportReferences(input domain.Observation) domain.ValidationReport {
	report := s.Report(input)
	if _, ok := domain.FindSpecies(s.species, input.Species); !ok {
		report.Add("species", "unknown")
	}
	if _, ok := domain.FindStation(s.stations, input.Station); !ok {
		report.Add("station", "unknown")
	}
	return report
}
