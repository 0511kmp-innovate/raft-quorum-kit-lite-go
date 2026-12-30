package engine

import "math"

func ClampUnit(v float64) float64 { if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 { return 0 }; if v > 1 { return 1 }; return v }

func NeumaierSum(vals []float64) float64 {
	var total, comp float64
	for _, x := range vals {
		if math.IsNaN(x) || math.IsInf(x, 0) { continue }
		t := total + x
		if math.Abs(total) >= math.Abs(x) { comp += (total - t) + x } else { comp += (x - t) + total }
		total = t
	}
	return total + comp
}

func StableSplitMix64(state uint64) uint64 {
	z := state + 0x9E3779B97F4A7C15
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

func JumpConsistentHash(key uint64, buckets int) int {
	if buckets < 1 { buckets = 1 }
	var b, j int64 = -1, 0
	k := key
	for j < int64(buckets) {
		b = j
		k = k*2862933555777941757 + 1
		j = int64(float64(b+1) * (2147483648.0 / float64((k>>33)+1)))
	}
	return int(b)
}
