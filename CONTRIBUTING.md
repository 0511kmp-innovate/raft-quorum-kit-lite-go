# Contributing — Zero-Dep Raft Election & Quorum Lease Core

1. Preserve strict DAG layering across:
1. **Stage 1 — Node state machine**
2. **Stage 2 — term/vote logic**
3. **Stage 3 — quorum lease**
4. **Stage 4 — transport/storage interfaces**
2. Run `go test ./...` with zero compiler warnings before submitting PRs.
