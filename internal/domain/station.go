package domain

type Station struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Region    string  `json:"region"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (s Station) Valid() bool {
	return s.ID != "" && s.Name != "" && s.Region != "" && s.Latitude >= -90 && s.Latitude <= 90 && s.Longitude >= -180 && s.Longitude <= 180
}
func DefaultStations() []Station {
	return []Station{{"north-meadow", "North Meadow", "Hokkaido", 43.1, 141.3}, {"river-edge", "River Edge", "Nagano", 36.6, 138.2}, {"cedar-ridge", "Cedar Ridge", "Shikoku", 33.8, 133.5}}
}
func FindStation(items []Station, id string) (Station, bool) {
	for index := range items {
		if items[index].ID == id {
			return items[index], true
		}
	}
	return Station{}, false
}
