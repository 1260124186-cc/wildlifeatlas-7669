package domain

import "time"

type Guide3 struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	Enabled bool   `json:"enabled"`
}

func NewGuide3(name string) Guide3 {
	return Guide3{Name: NormalizeName(name), Version: 1, Enabled: true}
}
func (g Guide3) Active() bool                   { return g.Enabled && g.Name != "" && g.Version > 0 }
func (g Guide3) Stamp(now time.Time) string     { return g.Name + "@" + now.UTC().Format(time.RFC3339) }
func (g Guide3) WithVersion(version int) Guide3 { g.Version = version; return g }
func (g Guide3) Disable() Guide3                { g.Enabled = false; return g }
func (g Guide3) Enable() Guide3                 { g.Enabled = true; return g }
func (g Guide3) Valid() bool                    { return g.Name != "" && g.Version >= 1 }
func (g Guide3) SameName(other Guide3) bool     { return NormalizeTag(g.Name) == NormalizeTag(other.Name) }
