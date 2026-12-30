package main

import (
	"fmt"
	"github.com/shipquiet/raft-quorum-kit-lite-go/pkg/engine"
)

func main() {
	rep, err := engine.RunFullPipeline()
	if err != nil { fmt.Println("error:", err); return }
	fmt.Printf("{\"permanent_id\":\"%s\",\"primary\":%.6f,\"novel\":%.6f}\n", rep.PermanentID, rep.PrimaryMetric, rep.NovelMetric)
}
