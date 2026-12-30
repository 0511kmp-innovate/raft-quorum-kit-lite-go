package engine

import ("fmt"; "strconv"; "strings")

func EncodeKvRecord(rec DomainRecord) (string, error) {
	if strings.TrimSpace(rec.RecordID) == "" { return "", NewDomainError("ERR_EMPTY_IDENTIFIER", "blank id") }
	act := 0; if rec.Active { act = 1 }
	return fmt.Sprintf("v=1|id=%s|p=%.6f|s=%.6f|c=%.6f|ts=%d|act=%d|ten=%s", rec.RecordID, rec.Primary, rec.Secondary, rec.Ceiling, rec.TimestampMs, act, rec.Tenant), nil
}

func DecodeKvRecord(raw string) (DomainRecord, error) {
	if raw == "" || len(raw) > 4096 { return DomainRecord{}, NewDomainError("ERR_IDENTIFIER_TOO_LONG", "bad frame") }
	m := map[string]string{}
	for _, tok := range strings.Split(strings.TrimSpace(raw), "|") {
		parts := strings.SplitN(tok, "=", 2)
		if len(parts) == 2 { m[parts[0]] = parts[1] }
	}
	if m["v"] != "1" || m["id"] == "" { return DomainRecord{}, NewDomainError("ERR_UNSUPPORTED_VERSION", "invalid version") }
	p, _ := strconv.ParseFloat(m["p"], 64)
	s, _ := strconv.ParseFloat(m["s"], 64)
	c, _ := strconv.ParseFloat(m["c"], 64)
	ts, _ := strconv.ParseInt(m["ts"], 10, 64)
	return DomainRecord{RecordID: m["id"], Primary: p, Secondary: s, Ceiling: c, TimestampMs: ts, Active: m["act"] != "0", Tenant: m["ten"]}, nil
}
