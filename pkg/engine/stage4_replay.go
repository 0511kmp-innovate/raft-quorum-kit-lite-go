package engine

import "fmt"

func ComputeReplayDigest(id string, primaryMetric, novelMetric float64) string {
	return ChainSha256("replay-v1", fmt.Sprintf("%s|%.8f|%.8f", id, primaryMetric, novelMetric))
}
