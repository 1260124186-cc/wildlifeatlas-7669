package storage

import (
	"encoding/json"
	"example.com/wildlifeatlas/internal/domain"
)

type snapshot struct {
	Observations []domain.Observation `json:"observations"`
}

func encodeSnapshot(items []domain.Observation) ([]byte, error) {
	return json.MarshalIndent(snapshot{Observations: items}, "", "  ")
}
func decodeSnapshot(data []byte) ([]domain.Observation, error) {
	var s snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return s.Observations, nil
}
