package domain

type Species struct {
	ScientificName string `json:"scientific_name"`
	CommonName     string `json:"common_name"`
	Protection     string `json:"protection"`
}

func (s Species) Valid() bool { return s.ScientificName != "" && s.CommonName != "" }
func DefaultSpecies() []Species {
	return []Species{{"Corvus corone", "乌鸦", "common"}, {"Parus major", "大山雀", "common"}, {"Lepus timidus", "雪兔", "protected"}, {"Cervus nippon", "梅花鹿", "protected"}}
}
func FindSpecies(items []Species, scientific string) (Species, bool) {
	for _, item := range items {
		if item.ScientificName == scientific {
			return item, true
		}
	}
	return Species{}, false
}
