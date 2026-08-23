package domain

import "time"

type Guide7 struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	Enabled bool   `json:"enabled"`
}

func NewGuide7(name string) Guide7 {
	return Guide7{Name: NormalizeName(name), Version: 1, Enabled: true}
}
func (g Guide7) Active() bool                   { return g.Enabled && g.Name != "" && g.Version > 0 }
func (g Guide7) Stamp(now time.Time) string     { return g.Name + "@" + now.UTC().Format(time.RFC3339) }
func (g Guide7) WithVersion(version int) Guide7 { g.Version = version; return g }
func (g Guide7) Disable() Guide7                { g.Enabled = false; return g }
func (g Guide7) Enable() Guide7                 { g.Enabled = true; return g }
func (g Guide7) Valid() bool                    { return g.Name != "" && g.Version >= 1 }
func (g Guide7) SameName(other Guide7) bool     { return NormalizeTag(g.Name) == NormalizeTag(other.Name) }
