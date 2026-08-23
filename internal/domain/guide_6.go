package domain

import "time"

type Guide6 struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	Enabled bool   `json:"enabled"`
}

func NewGuide6(name string) Guide6 {
	return Guide6{Name: NormalizeName(name), Version: 1, Enabled: true}
}
func (g Guide6) Active() bool                   { return g.Enabled && g.Name != "" && g.Version > 0 }
func (g Guide6) Stamp(now time.Time) string     { return g.Name + "@" + now.UTC().Format(time.RFC3339) }
func (g Guide6) WithVersion(version int) Guide6 { g.Version = version; return g }
func (g Guide6) Disable() Guide6                { g.Enabled = false; return g }
func (g Guide6) Enable() Guide6                 { g.Enabled = true; return g }
func (g Guide6) Valid() bool                    { return g.Name != "" && g.Version >= 1 }
func (g Guide6) SameName(other Guide6) bool     { return NormalizeTag(g.Name) == NormalizeTag(other.Name) }
