# Architecture — Zero-Dep Raft Election & Quorum Lease Core

## Pipeline Mapping
1. **Stage 1 — Node state machine**
2. **Stage 2 — term/vote logic**
3. **Stage 3 — quorum lease**
4. **Stage 4 — transport/storage interfaces**

## Module Inventory (45 Source, Test & Benchmark Files)
| File | Pipeline Layer | Lines | Responsibility |
| --- | --- | ---: | --- |
| `pkg/engine/errors.go` | Foundation | 76 | Typed 64-entry domain error catalog. |
| `pkg/engine/config.go` | Foundation | 61 | Bounded capacity limits & calibration presets. |
| `pkg/engine/types_model.go` | Foundation | 11 | Canonical DomainRecord & PipelineReport structs. |
| `pkg/engine/math_primitives.go` | Foundation | 35 | Neumaier summation, SplitMix64 & Jump Consistent Hash. |
| `pkg/engine/checksums.go` | Foundation | 50 | Castagnoli CRC32C table & SHA-256 chain helper. |
| `pkg/engine/stage1_schema.go` | Stage 1: Node state machine | 24 | KV record codec & version verifier. |
| `pkg/engine/stage1_sanitizer.go` | Stage 1: Node state machine | 24 | ASCII & IEEE-754 scrubber. |
| `pkg/engine/stage1_framer.go` | Stage 1: Node state machine | 19 | Byte-bounded backpressure batch framer. |
| `pkg/engine/stage1_dedup.go` | Stage 1: Node state machine | 23 | Dual-generation sliding idempotency filter. |
| `pkg/engine/stage1_adapter.go` | Stage 1: Node state machine | 8 | Bounded memory intake adapter. |
| `pkg/engine/stage1_vectors.go` | Stage 1: Node state machine | 2 | Golden fixture vectors for Zero-Dep Raft Election & Quorum Lease Core. |
| `pkg/engine/stage2_validator.go` | Stage 2: term/vote logic | 15 | Monotonic contract & watermark validator. |
| `pkg/engine/stage2_policy.go` | Stage 2: term/vote logic | 22 | Deny-Overrides policy engine with TTL expiry. |
| `pkg/engine/stage2_normalizer.go` | Stage 2: term/vote logic | 6 | Min-max & basis-point unit normalizer. |
| `pkg/engine/stage2_dag.go` | Stage 2: term/vote logic | 22 | Kahn topological DAG acyclicity verifier. |
| `pkg/engine/stage2_quarantine.go` | Stage 2: term/vote logic | 10 | Dead-letter quarantine store with retry backoff. |
| `pkg/engine/stage2_rules_lut.go` | Stage 2: term/vote logic | 2 | Stage-2 domain calibration parameters. |
| `pkg/engine/stage3_kernel.go` | Stage 3: quorum lease | 10 | Primary workflow-bus Go kernel. |
| `pkg/engine/stage3_novel_engine.go` | Stage 3: quorum lease | 42 | Novel domain algorithm (merkle-crdt-raft) |
| `pkg/engine/stage3_state_machine.go` | Stage 3: quorum lease | 7 | Lifecycle DFA state machine. |
| `pkg/engine/stage3_scoring.go` | Stage 3: quorum lease | 7 | Compensated weighted aggregator. |
| `pkg/engine/stage3_partitioner.go` | Stage 3: quorum lease | 2 | Consistent shard partitioner. |
| `pkg/engine/stage3_journal.go` | Stage 3: quorum lease | 24 | Tamper-evident hash-chained journal. |
| `pkg/engine/stage3_window.go` | Stage 3: quorum lease | 7 | Sliding-window EWMA tracker. |
| `pkg/engine/stage3_solver_lut.go` | Stage 3: quorum lease | 2 | Repo mathematical constants. |
| `pkg/engine/stage4_lru_cache.go` | Stage 4: transport/storage interfaces | 16 | Bounded LRU cache. |
| `pkg/engine/stage4_token_bucket.go` | Stage 4: transport/storage interfaces | 14 | Monotonic Token Bucket limiter. |
| `pkg/engine/stage4_circuit_breaker.go` | Stage 4: transport/storage interfaces | 9 | CLOSED/OPEN/HALF_OPEN circuit breaker. |
| `pkg/engine/stage4_exporter.go` | Stage 4: transport/storage interfaces | 8 | Secret-redacting Prometheus exporter. |
| `pkg/engine/stage4_pro_scheduler.go` | Stage 5: Telemetry & Operational Runner | 4 | Weighted fair partition scheduler. |
| `pkg/engine/stage4_telemetry.go` | Stage 5: Telemetry & Operational Runner | 7 | Fixed-bucket HDR latency histogram. |
| `pkg/engine/stage4_replay.go` | Stage 5: Telemetry & Operational Runner | 7 | Canonical checkpoint replay digest. |
| `pkg/engine/stage3_orchestrator.go` | Stage 3: quorum lease | 41 | Pure Stage 1->N DAG orchestrator. |
| `cmd/cli/main.go` | Stage 5: Telemetry & Operational Runner | 12 | Go CLI entrypoint executing Stage 1->N + novel kernel. |
| `tests/unit_core_test.go` | Verification Suite | 13 | Go verification suite 1: orchestrator, novel kernel, cycle & NaN checks. |
| `tests/domain_novel_test.go` | Verification Suite | 13 | Go verification suite 2: orchestrator, novel kernel, cycle & NaN checks. |
| `tests/boundary_guards_test.go` | Verification Suite | 13 | Go verification suite 3: orchestrator, novel kernel, cycle & NaN checks. |
| `tests/property_invariants_test.go` | Verification Suite | 13 | Go verification suite 4: orchestrator, novel kernel, cycle & NaN checks. |
| `tests/integration_pipeline_test.go` | Verification Suite | 13 | Go verification suite 5: orchestrator, novel kernel, cycle & NaN checks. |
| `tests/adversarial_corruption_test.go` | Verification Suite | 13 | Go verification suite 6: orchestrator, novel kernel, cycle & NaN checks. |
| `tests/concurrency_churn_test.go` | Verification Suite | 13 | Go verification suite 7: orchestrator, novel kernel, cycle & NaN checks. |
| `tests/smoke_cli_test.go` | Verification Suite | 13 | Go verification suite 8: orchestrator, novel kernel, cycle & NaN checks. |
| `benchmarks/bench_steady_test.go` | Benchmarks | 3 | Go steady-state benchmark. |
| `benchmarks/bench_memory.go` | Benchmarks | 3 | Bounded memory cap checker. |
| `examples/quickstart.go` | Examples | 3 | Minimal Go quickstart. |
