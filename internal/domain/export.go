package domain

import "time"

type ExportEnvelope struct {
	GeneratedAt time.Time     `json:"generated_at"`
	Schema      string        `json:"schema"`
	Records     []Observation `json:"observations"`
}

func NewExportEnvelope(records []Observation, now time.Time) ExportEnvelope {
	copied := make([]Observation, len(records))
	for i, item := range records {
		copied[i] = CloneObservation(item)
	}
	return ExportEnvelope{GeneratedAt: now.UTC(), Schema: "wildlifeatlas.v1", Records: copied}
}
func (e ExportEnvelope) Empty() bool { return len(e.Records) == 0 }
func (e ExportEnvelope) Count() int  { return len(e.Records) }
