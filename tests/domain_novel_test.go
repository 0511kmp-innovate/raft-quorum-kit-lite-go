package tests

import ("math"; "testing"; "github.com/shipquiet/raft-quorum-kit-lite-go/pkg/engine")

func TestSuite2Invariant(t *testing.T) {
	rep, err := engine.RunFullPipeline()
	if err != nil || !rep.Accepted || math.IsNaN(rep.PrimaryMetric) || math.IsNaN(rep.NovelMetric) {
		t.Fatalf("unexpected failure: %v", err)
	}
	if _, err := engine.VerifyAcyclicKahn([][2]string{{"a", "b"}, {"b", "a"}}); err == nil {
		t.Fatalf("expected cycle error")
	}
}
