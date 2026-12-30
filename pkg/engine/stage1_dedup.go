package engine

import "strings"

type SlidingIdempotencyFilter struct { cap int; cur, prev map[string]string; Suppressed int }
func NewSlidingIdempotencyFilter(cap int) *SlidingIdempotencyFilter {
	return &SlidingIdempotencyFilter{cap: cap, cur: map[string]string{}, prev: map[string]string{}}
}
func (d *SlidingIdempotencyFilter) AcceptOrReject(key, payload string) (bool, error) {
	if strings.TrimSpace(key) == "" { return false, NewDomainError("ERR_EMPTY_IDENTIFIER", "key blank") }
	dig := Crc32cHex(payload)
	if old, ok := d.cur[key]; ok {
		if old != dig { return false, NewDomainError("ERR_IDEMPOTENCY_CONFLICT", "payload mismatch") }
		d.Suppressed++; return false, nil
	}
	if old, ok := d.prev[key]; ok {
		if old != dig { return false, NewDomainError("ERR_IDEMPOTENCY_CONFLICT", "payload mismatch") }
		d.Suppressed++; return false, nil
	}
	if len(d.cur) >= d.cap { d.prev = d.cur; d.cur = map[string]string{} }
	d.cur[key] = dig
	return true, nil
}
