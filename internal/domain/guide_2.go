package domain

import "time"

type Guide2 struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	Enabled bool   `json:"enabled"`
}

func NewGuide2(name string) Guide2 {
	return Guide2{Name: NormalizeName(name), Version: 1, Enabled: true}
}
func (g Guide2) Active() bool                   { return g.Enabled && g.Name != "" && g.Version > 0 }
func (g Guide2) Stamp(now time.Time) string     { return g.Name + "@" + now.UTC().Format(time.RFC3339) }
func (g Guide2) WithVersion(version int) Guide2 { g.Version = version; return g }
func (g Guide2) Disable() Guide2                { g.Enabled = false; return g }
func (g Guide2) Enable() Guide2                 { g.Enabled = true; return g }
func (g Guide2) Valid() bool                    { return g.Name != "" && g.Version >= 1 }
func (g Guide2) SameName(other Guide2) bool     { return NormalizeTag(g.Name) == NormalizeTag(other.Name) }
