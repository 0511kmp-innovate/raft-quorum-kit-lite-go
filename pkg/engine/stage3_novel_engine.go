// Zero-Dep Raft Election & Quorum Lease Core (#13) — Novel Domain Kernel: Hybrid Logical Clock, LWW-CRDT Semilattice & Raft Quorum Lease
package engine

import (
	"fmt"
	"math"
)

func NovelFamilyName() string {
	return "merkle-crdt-raft"
}

func ClampPoincareRadius(norm float64) (float64, error) {
	if math.IsNaN(norm) || math.IsInf(norm, 0) || norm < 0 {
		return 0, NewDomainError("ERR_NON_FINITE_INPUT", "invalid norm")
	}
	if norm > 1.0-1e-6 {
		return 1.0 - 1e-6, nil
	}
	return norm, nil
}

func IsQuorumSafe(ackNodes, totalNodes, leaseMs int) (bool, error) {
	if totalNodes <= 0 || ackNodes < 0 || leaseMs < 0 {
		return false, NewDomainError("ERR_NEGATIVE_MAGNITUDE", "invalid quorum inputs")
	}
	return ackNodes >= (totalNodes/2+1) && leaseMs > 0, nil
}

func EvaluateNovelKernel(primary, secondary float64, seedID uint64) (float64, error) {
	if math.IsNaN(primary) || math.IsInf(primary, 0) || math.IsNaN(secondary) || math.IsInf(secondary, 0) || primary < 0 || secondary < 0 {
		return 0, NewDomainError("ERR_NON_FINITE_INPUT", "invalid scalar")
	}
	r, err := ClampPoincareRadius(math.Min(0.999, primary/(primary+secondary+100.0)))
	if err != nil {
		return 0, err
	}
	tag := fmt.Sprintf("merkle-crdt-raft:%d:%d", seedID, uint64(primary))
	h := Crc32cU32([]byte(tag))
	val := r*0.7 + (float64(h%1000)/1000.0)*0.3
	return ClampUnit(val), nil
}
