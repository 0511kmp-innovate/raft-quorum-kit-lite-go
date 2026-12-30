package engine

import "fmt"

type DomainRecord struct { RecordID string; Primary float64; Secondary float64; Ceiling float64; TimestampMs int64; Active bool; Tenant string }

func SampleRecord(idx int) DomainRecord {
	return DomainRecord{RecordID: fmt.Sprintf("raft-quorum-kit-%d", idx), Primary: float64(idx*14 + 120), Secondary: 24.0, Ceiling: float64((idx + 5) * 100), TimestampMs: 1750000000000 + int64(idx)*1000, Active: true, Tenant: "org-core"}
}

type PipelineReport struct { PermanentID string; Edition string; Archetype string; Accepted bool; PrimaryMetric float64; NovelMetric float64; Digest string; ReplayDigest string }
