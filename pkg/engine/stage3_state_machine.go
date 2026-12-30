package engine
type PipelineStateMachine struct { State string }
func NewPipelineStateMachine() *PipelineStateMachine { return &PipelineStateMachine{State: "INIT"} }
func (s *PipelineStateMachine) Transition(next string) error {
	if (s.State == "INIT" && next == "VALIDATED") || (s.State == "VALIDATED" && next == "COMPUTED") || (s.State == "COMPUTED" && next == "COMMITTED") { s.State = next; return nil }
	return NewDomainError("ERR_INVALID_STATE_TRANSITION", "illegal state jump")
}
