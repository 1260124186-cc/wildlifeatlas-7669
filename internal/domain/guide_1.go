package domain

import "time"

type Guide1 struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	Enabled bool   `json:"enabled"`
}

func NewGuide1(name string) Guide1 {
	return Guide1{Name: NormalizeName(name), Version: 1, Enabled: true}
}
func (g Guide1) Active() bool                   { return g.Enabled && g.Name != "" && g.Version > 0 }
func (g Guide1) Stamp(now time.Time) string     { return g.Name + "@" + now.UTC().Format(time.RFC3339) }
func (g Guide1) WithVersion(version int) Guide1 { g.Version = version; return g }
func (g Guide1) Disable() Guide1                { g.Enabled = false; return g }
func (g Guide1) Enable() Guide1                 { g.Enabled = true; return g }
func (g Guide1) Valid() bool                    { return g.Name != "" && g.Version >= 1 }
func (g Guide1) SameName(other Guide1) bool     { return NormalizeTag(g.Name) == NormalizeTag(other.Name) }
