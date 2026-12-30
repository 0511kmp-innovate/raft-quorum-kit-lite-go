package main
import ("fmt"; "github.com/shipquiet/raft-quorum-kit-lite-go/pkg/engine")
func main() { r, _ := engine.RunFullPipeline(); fmt.Println(r) }
