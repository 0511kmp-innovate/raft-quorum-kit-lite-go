package engine

import "math"

func MinMaxNormalize(val, low, high float64) float64 { return ClampUnit((val - low) / math.Max(EpsilonFloor, high-low)) }
func ToBasisPoints(u float64) int { return int(math.Round(ClampUnit(u) * 10000)) }
