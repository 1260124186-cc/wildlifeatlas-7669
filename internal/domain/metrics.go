package domain

type CountBucket struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

func NewCountBucket(label string, value int) CountBucket {
	return CountBucket{Label: label, Value: value}
}
func (b CountBucket) Positive() bool            { return b.Value > 0 }
func (b CountBucket) Add(value int) CountBucket { b.Value += value; return b }
func (b CountBucket) Merge(other CountBucket) CountBucket {
	if b.Label == "" {
		b.Label = other.Label
	}
	b.Value += other.Value
	return b
}
func SumBuckets(values []CountBucket) int {
	sum := 0
	for _, value := range values {
		sum += value.Value
	}
	return sum
}
