package engine

import "math"

type TokenBucketLimiter struct { cap, tokens, rateMs float64; lastMs int64 }
func NewTokenBucketLimiter(cap, refillSec float64, startMs int64) *TokenBucketLimiter {
	return &TokenBucketLimiter{cap: cap, tokens: cap, rateMs: refillSec / 1000.0, lastMs: startMs}
}
func (t *TokenBucketLimiter) Consume(cost float64, nowMs int64) error {
	if nowMs < t.lastMs || cost < 0 { return NewDomainError("ERR_NEGATIVE_MAGNITUDE", "invalid clock") }
	t.tokens = math.Min(t.cap, t.tokens+float64(nowMs-t.lastMs)*t.rateMs); t.lastMs = nowMs
	if t.tokens+1e-12 < cost { return NewDomainError("ERR_TOKEN_BUCKET_EMPTY", "bucket exhausted") }
	t.tokens = math.Max(0, t.tokens-cost); return nil
}
