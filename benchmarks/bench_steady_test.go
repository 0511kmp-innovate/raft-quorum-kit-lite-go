package benchmarks
import ("testing"; "github.com/shipquiet/raft-quorum-kit-lite-go/pkg/engine")
func BenchmarkPipeline(b *testing.B) { for i := 0; i < b.N; i++ { _, _ = engine.RunFullPipeline() } }
