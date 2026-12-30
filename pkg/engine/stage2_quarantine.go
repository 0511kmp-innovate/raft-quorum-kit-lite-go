package engine

type QuarantinedEvent struct { RecordID, ErrorKey string; Attempts int; NextRetryMs int64 }
type QuarantineStore struct { cap int; items []QuarantinedEvent }
func NewQuarantineStore(cap int) *QuarantineStore { return &QuarantineStore{cap: cap} }
func (q *QuarantineStore) Push(id, key string, nowMs int64, attempts int) {
	delay := int64(250 << attempts); if delay > 30000 { delay = 30000 }
	if len(q.items) >= q.cap { q.items = q.items[1:] }
	q.items = append(q.items, QuarantinedEvent{RecordID: id, ErrorKey: key, Attempts: attempts, NextRetryMs: nowMs + delay})
}
