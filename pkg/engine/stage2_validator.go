package engine

import "math"

type MonotonicContractValidator struct { lastTs, maxSkew int64 }
func NewMonotonicContractValidator(skew int64) *MonotonicContractValidator { return &MonotonicContractValidator{maxSkew: skew} }
func (v *MonotonicContractValidator) Validate(rec DomainRecord) error {
	if !rec.Active { return NewDomainError("ERR_POLICY_EXPLICIT_DENY", "inactive") }
	if math.IsNaN(rec.Primary) || math.IsNaN(rec.Secondary) || rec.Primary < 0 || rec.Secondary < 0 || rec.Ceiling <= 0 {
		return NewDomainError("ERR_NON_FINITE_INPUT", "invalid domain parameters")
	}
	if rec.TimestampMs+v.maxSkew < v.lastTs { return NewDomainError("ERR_WATERMARK_REGRESSION", "skew regression") }
	if rec.TimestampMs > v.lastTs { v.lastTs = rec.TimestampMs }
	return nil
}
