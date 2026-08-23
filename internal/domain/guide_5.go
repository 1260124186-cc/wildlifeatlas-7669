package domain

import "time"

type Guide5 struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	Enabled bool   `json:"enabled"`
}

func NewGuide5(name string) Guide5 {
	return Guide5{Name: NormalizeName(name), Version: 1, Enabled: true}
}
func (g Guide5) Active() bool                   { return g.Enabled && g.Name != "" && g.Version > 0 }
func (g Guide5) Stamp(now time.Time) string     { return g.Name + "@" + now.UTC().Format(time.RFC3339) }
func (g Guide5) WithVersion(version int) Guide5 { g.Version = version; return g }
func (g Guide5) Disable() Guide5                { g.Enabled = false; return g }
func (g Guide5) Enable() Guide5                 { g.Enabled = true; return g }
func (g Guide5) Valid() bool                    { return g.Name != "" && g.Version >= 1 }
func (g Guide5) SameName(other Guide5) bool     { return NormalizeTag(g.Name) == NormalizeTag(other.Name) }
