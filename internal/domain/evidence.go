package domain

import "strings"

type Evidence struct {
	Kind      string `json:"kind"`
	Reference string `json:"reference"`
}

func (e Evidence) Valid() bool {
	return strings.TrimSpace(e.Kind) != "" && strings.TrimSpace(e.Reference) != ""
}
func NormalizeEvidence(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			out = append(out, v)
			seen[v] = true
		}
	}
	return out
}
