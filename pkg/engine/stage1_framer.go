package engine

type FrameBatch struct { Seq uint64; TotalBytes int; Items []string }
type BackpressureFramer struct { maxBytes, maxItems, curBytes int; seq uint64; buf []string }
func NewBackpressureFramer(maxBytes, maxItems int) *BackpressureFramer { return &BackpressureFramer{maxBytes: maxBytes, maxItems: maxItems} }
func (f *BackpressureFramer) Push(payload string) (*FrameBatch, error) {
	if len(payload) > f.maxBytes { return nil, NewDomainError("ERR_BATCH_CAPACITY_EXCEEDED", "oversize") }
	var flushed *FrameBatch
	if len(f.buf) > 0 && (f.curBytes+len(payload) > f.maxBytes || len(f.buf) >= f.maxItems) { flushed = f.Flush() }
	f.buf = append(f.buf, payload); f.curBytes += len(payload)
	return flushed, nil
}
func (f *BackpressureFramer) Flush() *FrameBatch {
	if len(f.buf) == 0 { return nil }
	f.seq++
	out := &FrameBatch{Seq: f.seq, TotalBytes: f.curBytes, Items: append([]string{}, f.buf...)}
	f.buf = nil; f.curBytes = 0
	return out
}
