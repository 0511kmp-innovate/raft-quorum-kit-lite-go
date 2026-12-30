package engine
type CircuitBreaker struct { threshold int; cooldownMs int64; State string; failures int; openedAt int64 }
func NewCircuitBreaker(threshold int, cooldownMs int64) *CircuitBreaker { return &CircuitBreaker{threshold: threshold, cooldownMs: cooldownMs, State: "CLOSED"} }
func (b *CircuitBreaker) AllowRequest(nowMs int64) error {
	if b.State == "OPEN" { if nowMs >= b.openedAt+b.cooldownMs { b.State = "HALF_OPEN"; return nil }; return NewDomainError("ERR_CIRCUIT_BREAKER_OPEN", "open") }
	return nil
}
func (b *CircuitBreaker) RecordFailure(nowMs int64) { b.failures++; if b.State == "HALF_OPEN" || b.failures >= b.threshold { b.State = "OPEN"; b.openedAt = nowMs } }
func (b *CircuitBreaker) RecordSuccess() { b.failures = 0; b.State = "CLOSED" }
