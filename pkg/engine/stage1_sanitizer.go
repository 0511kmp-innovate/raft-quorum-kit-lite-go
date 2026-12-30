package engine

import ("math"; "strings")

func CleanIdentifier(raw string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(raw); i++ { if raw[i] >= 32 && raw[i] < 127 { b.WriteByte(raw[i]) } }
	out := strings.TrimSpace(b.String())
	if out == "" { return "", NewDomainError("ERR_EMPTY_IDENTIFIER", "empty identifier") }
	if len(out) > 256 { return "", NewDomainError("ERR_IDENTIFIER_TOO_LONG", ">256 bytes") }
	return out, nil
}

func SanitizeRecord(rec DomainRecord) (DomainRecord, error) {
	id, err := CleanIdentifier(rec.RecordID); if err != nil { return DomainRecord{}, err }
	ten, err := CleanIdentifier(rec.Tenant); if err != nil { return DomainRecord{}, err }
	if math.IsNaN(rec.Primary) || math.IsInf(rec.Primary, 0) || math.IsNaN(rec.Secondary) || math.IsNaN(rec.Ceiling) {
		return DomainRecord{}, NewDomainError("ERR_NON_FINITE_INPUT", "NaN/Inf scrubbed")
	}
	if rec.Primary < 0 || rec.Secondary < 0 { return DomainRecord{}, NewDomainError("ERR_NEGATIVE_MAGNITUDE", "negative input") }
	rec.RecordID, rec.Tenant = id, ten
	if rec.Ceiling < EpsilonFloor { rec.Ceiling = EpsilonFloor }
	return rec, nil
}
