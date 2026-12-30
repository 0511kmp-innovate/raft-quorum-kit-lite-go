package engine

import ("sort"; "strings")

type PolicyRule struct { RuleID, TenantPrefix, Effect string; Priority int; ExpiresAtMs int64 }
type DenyOverridesPolicyEngine struct { rules []PolicyRule }
func NewDenyOverridesPolicyEngine(rules []PolicyRule) *DenyOverridesPolicyEngine {
	cp := append([]PolicyRule{}, rules...)
	sort.Slice(cp, func(i, j int) bool { if cp[i].Priority != cp[j].Priority { return cp[i].Priority > cp[j].Priority }; return cp[i].Effect == "DENY" })
	return &DenyOverridesPolicyEngine{rules: cp}
}
func (e *DenyOverridesPolicyEngine) Authorize(tenant string, nowMs int64) (PolicyRule, error) {
	var allow *PolicyRule
	for _, r := range e.rules {
		if !strings.HasPrefix(tenant, r.TenantPrefix) { continue }
		if r.ExpiresAtMs > 0 && nowMs > r.ExpiresAtMs { return PolicyRule{}, NewDomainError("ERR_EXPIRED_CAPABILITY", "expired rule") }
		if r.Effect == "DENY" { return PolicyRule{}, NewDomainError("ERR_POLICY_EXPLICIT_DENY", "explicit deny") }
		if r.Effect == "ALLOW" && allow == nil { cp := r; allow = &cp }
	}
	if allow == nil { return PolicyRule{}, NewDomainError("ERR_POLICY_EXPLICIT_DENY", "default deny") }
	return *allow, nil
}
