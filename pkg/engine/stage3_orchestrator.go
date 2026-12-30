package engine

import "fmt"

type PipelineOrchestrator struct {
	dedup     *SlidingIdempotencyFilter
	validator *MonotonicContractValidator
	policy    *DenyOverridesPolicyEngine
	journal   *HashChainedJournal
	cache     *BoundedLruCache
}
func NewPipelineOrchestrator() *PipelineOrchestrator {
	return &PipelineOrchestrator{
		dedup:     NewSlidingIdempotencyFilter(512),
		validator: NewMonotonicContractValidator(60000),
		policy:    NewDenyOverridesPolicyEngine([]PolicyRule{{RuleID: "allow", TenantPrefix: "org-", Effect: "ALLOW", Priority: 10}}),
		journal:   NewHashChainedJournal(4096),
		cache:     NewBoundedLruCache(128),
	}
}
func (o *PipelineOrchestrator) Execute(rec DomainRecord) (PipelineReport, error) {
	if _, err := VerifyAcyclicKahn([][2]string{{"s1", "s2"}, {"s2", "s3"}, {"s3", "s4"}}); err != nil { return PipelineReport{}, err }
	clean, err := SanitizeRecord(rec); if err != nil { return PipelineReport{}, err }
	wire, err := EncodeKvRecord(clean); if err != nil { return PipelineReport{}, err }
	decoded, err := DecodeKvRecord(wire); if err != nil { return PipelineReport{}, err }
	if c, ok := o.cache.Get(wire); ok { return c.(PipelineReport), nil }
	if _, err := o.dedup.AcceptOrReject(decoded.RecordID, wire); err != nil { return PipelineReport{}, err }
	if _, err := o.policy.Authorize(decoded.Tenant, decoded.TimestampMs); err != nil { return PipelineReport{}, err }
	if err := o.validator.Validate(decoded); err != nil { return PipelineReport{}, err }
	fsm := NewPipelineStateMachine(); _ = fsm.Transition("VALIDATED")
	core, err := EvaluateDomainKernel(decoded); if err != nil { return PipelineReport{}, err }
	novel, err := EvaluateNovelKernel(decoded.Primary, decoded.Secondary, 13); if err != nil { return PipelineReport{}, err }
	_ = fsm.Transition("COMPUTED")
	blk := o.journal.Append(fmt.Sprintf("%s:%.8f:%.8f", decoded.RecordID, core, novel))
	if err := o.journal.VerifyIntegrity(); err != nil { return PipelineReport{}, err }
	_ = fsm.Transition("COMMITTED")
	rep := PipelineReport{PermanentID: "013-zero-dep-raft-election-and", Edition: "lite", Archetype: "workflow-bus", Accepted: true, PrimaryMetric: core, NovelMetric: novel, Digest: blk.BlockHash, ReplayDigest: ComputeReplayDigest(decoded.RecordID, core, novel)}
	o.cache.Put(wire, rep)
	return rep, nil
}
func RunFullPipeline() (PipelineReport, error) { return NewPipelineOrchestrator().Execute(SampleRecord(13)) }
