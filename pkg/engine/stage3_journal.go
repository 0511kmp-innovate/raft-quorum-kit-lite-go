package engine

import ("fmt"; "strings")

type JournalBlock struct { Seq uint64; Payload, PrevHash, BlockHash string }
type HashChainedJournal struct { cap int; Blocks []JournalBlock }
func NewHashChainedJournal(cap int) *HashChainedJournal { return &HashChainedJournal{cap: cap} }
func (j *HashChainedJournal) Append(payload string) JournalBlock {
	prev := strings.Repeat("0", 64); seq := uint64(1)
	if len(j.Blocks) > 0 { last := j.Blocks[len(j.Blocks)-1]; prev = last.BlockHash; seq = last.Seq + 1 }
	dig := ChainSha256(prev, fmt.Sprintf("%d:%s", seq, payload))
	blk := JournalBlock{Seq: seq, Payload: payload, PrevHash: prev, BlockHash: dig}
	if len(j.Blocks) >= j.cap { j.Blocks = j.Blocks[1:] }
	j.Blocks = append(j.Blocks, blk); return blk
}
func (j *HashChainedJournal) VerifyIntegrity() error {
	for i, blk := range j.Blocks {
		expPrev := strings.Repeat("0", 64); if i > 0 { expPrev = j.Blocks[i-1].BlockHash }
		if blk.PrevHash != expPrev || blk.BlockHash != ChainSha256(blk.PrevHash, fmt.Sprintf("%d:%s", blk.Seq, blk.Payload)) {
			return NewDomainError("ERR_CHECKPOINT_HASH_MISMATCH", "journal tampered")
		}
	}
	return nil
}
