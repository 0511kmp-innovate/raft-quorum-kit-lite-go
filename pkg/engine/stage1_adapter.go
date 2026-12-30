package engine

type MemoryIntakeAdapter struct { cap int; items []DomainRecord }
func NewMemoryIntakeAdapter(cap int) *MemoryIntakeAdapter { return &MemoryIntakeAdapter{cap: cap} }
func (a *MemoryIntakeAdapter) Push(r DomainRecord) error {
	if len(a.items) >= a.cap { return NewDomainError("ERR_BATCH_CAPACITY_EXCEEDED", "queue full") }
	a.items = append(a.items, r); return nil
}
