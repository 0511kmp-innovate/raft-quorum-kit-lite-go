package engine
type SlidingWindowTracker struct { Ewma float64; init bool; alpha float64 }
func NewSlidingWindowTracker(alpha float64) *SlidingWindowTracker { return &SlidingWindowTracker{alpha: alpha} }
func (w *SlidingWindowTracker) Record(v float64) float64 {
	if !w.init { w.init = true; w.Ewma = v } else { w.Ewma = w.alpha*v + (1-w.alpha)*w.Ewma }
	return w.Ewma
}
