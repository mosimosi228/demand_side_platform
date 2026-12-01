package ctr

// PriorClicks и PriorImpressions сглаживают CTR: новый креатив без статы получает долю.
const (
	PriorClicks      = 1
	PriorImpressions = 100
)

// Smooth считает (клики + 1) / (показы + 100).
func Smooth(clicks, impressions uint64) float64 {
	return float64(clicks+PriorClicks) / float64(impressions+PriorImpressions)
}
