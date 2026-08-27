package domain

import "time"

type Guide4 struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	Enabled bool   `json:"enabled"`
}

func NewGuide4(name string) Guide4 {
	return Guide4{Name: NormalizeName(name), Version: 1, Enabled: true}
}
func (g Guide4) Active() bool                   { return g.Enabled && g.Name != "" && g.Version > 0 }
func (g Guide4) Stamp(now time.Time) string     { return g.Name + "@" + now.UTC().Format(time.RFC3339) }
func (g Guide4) WithVersion(version int) Guide4 { g.Version = version; return g }
func (g Guide4) Disable() Guide4                { g.Enabled = false; return g }
func (g Guide4) Enable() Guide4                 { g.Enabled = true; return g }
func (g Guide4) Valid() bool                    { return g.Name != "" && g.Version >= 1 }
func (g Guide4) SameName(other Guide4) bool     { return NormalizeTag(g.Name) == NormalizeTag(other.Name) }
