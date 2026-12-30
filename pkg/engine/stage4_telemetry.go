package engine
var hdrBounds = []float64{10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000, 50000, 250000}
type FixedHdrHistogram struct { counts [13]int; Total int }
func (h *FixedHdrHistogram) RecordUs(us float64) {
	idx := 12; for i, b := range hdrBounds { if us <= b { idx = i; break } }
	h.counts[idx]++; h.Total++
}
