package catalog

import (
	"example.com/wildlifeatlas/internal/domain"
	"sort"
)

func FilterPublished(items []domain.Observation) []domain.Observation {
	out := make([]domain.Observation, 0, len(items))
	for _, item := range items {
		if item.IsVisible() {
			out = append(out, domain.CloneObservation(item))
		}
	}
	return out
}
func FilterByStation(items []domain.Observation, station string) []domain.Observation {
	out := make([]domain.Observation, 0, len(items))
	for _, item := range items {
		if item.Station == station {
			out = append(out, domain.CloneObservation(item))
		}
	}
	return out
}
func StableBySpecies(items []domain.Observation) []domain.Observation {
	out := append([]domain.Observation(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Species == out[j].Species {
			return out[i].ID < out[j].ID
		}
		return out[i].Species < out[j].Species
	})
	return out
}
func Limit(items []domain.Observation, max int) []domain.Observation {
	if max < 0 {
		max = 0
	}
	if len(items) <= max {
		return items
	}
	return items[:max]
}
