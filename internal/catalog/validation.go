package catalog

import (
	"example.com/wildlifeatlas/internal/domain"
	"strings"
)

func (s *Service) validateReferences(o domain.Observation) error {
	if _, ok := domain.FindSpecies(s.species, o.Species); !ok {
		return domain.Validation("unknown species")
	}
	if _, ok := domain.FindStation(s.stations, o.Station); !ok {
		return domain.Validation("unknown station")
	}
	return nil
}
func normalizeObservation(o domain.Observation) domain.Observation {
	o.Species = strings.TrimSpace(o.Species)
	o.CommonName = strings.TrimSpace(o.CommonName)
	o.Station = strings.TrimSpace(o.Station)
	o.Summary = strings.TrimSpace(o.Summary)
	for i := range o.Evidence {
		o.Evidence[i] = strings.TrimSpace(o.Evidence[i])
	}
	return o
}
func (s *Service) validateNew(o domain.Observation) error {
	o = normalizeObservation(o)
	if err := o.Validate(s.now()); err != nil {
		return err
	}
	return s.validateReferences(o)
}
