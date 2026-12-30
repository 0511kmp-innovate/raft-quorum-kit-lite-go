package engine

import "math"

func EvaluateDomainKernel(rec DomainRecord) (float64, error) {
	if !rec.Active { return 0, NewDomainError("ERR_POLICY_EXPLICIT_DENY", "inactive") }
	if math.IsNaN(rec.Primary) || math.IsNaN(rec.Secondary) || rec.Primary < 0 || rec.Secondary < 0 { return 0, NewDomainError("ERR_NON_FINITE_INPUT", "invalid domain field") }
	denom := math.Max(rec.Ceiling, EpsilonFloor)
	return ClampUnit((rec.Primary + rec.Secondary*0.5) / denom), nil
}
