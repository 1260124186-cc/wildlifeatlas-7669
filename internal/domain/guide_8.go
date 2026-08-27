package domain

import "time"

type Guide8 struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	Enabled bool   `json:"enabled"`
}

func NewGuide8(name string) Guide8 {
	return Guide8{Name: NormalizeName(name), Version: 1, Enabled: true}
}
func (g Guide8) Active() bool                   { return g.Enabled && g.Name != "" && g.Version > 0 }
func (g Guide8) Stamp(now time.Time) string     { return g.Name + "@" + now.UTC().Format(time.RFC3339) }
func (g Guide8) WithVersion(version int) Guide8 { g.Version = version; return g }
func (g Guide8) Disable() Guide8                { g.Enabled = false; return g }
func (g Guide8) Enable() Guide8                 { g.Enabled = true; return g }
func (g Guide8) Valid() bool                    { return g.Name != "" && g.Version >= 1 }
func (g Guide8) SameName(other Guide8) bool     { return NormalizeTag(g.Name) == NormalizeTag(other.Name) }
