package engine

import "strings"

func RedactSensitive(s string) string {
	s = strings.ReplaceAll(s, "sk_live_", "[REDACTED]")
	return strings.ReplaceAll(s, "AKIA", "[REDACTED]")
}
