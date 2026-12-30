package engine
type FairPartitionScheduler struct { lanes [][]string }
func NewFairPartitionScheduler() *FairPartitionScheduler { return &FairPartitionScheduler{lanes: make([][]string, PartitionCount)} }
func (s *FairPartitionScheduler) Enqueue(shard int, id string) { l := shard % len(s.lanes); s.lanes[l] = append(s.lanes[l], id) }
