package engine
func AggregateWeightedScore(factors [][2]float64) float64 {
	var wts, nums []float64
	for _, pair := range factors { if pair[1] > 0 { wts = append(wts, pair[1]); nums = append(nums, pair[0]*pair[1]) } }
	d := NeumaierSum(wts); if d < 1e-12 { d = 1e-12 }
	return ClampUnit(NeumaierSum(nums) / d)
}
