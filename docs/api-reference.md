# API Reference

- **Pipeline:** Node state machine → term/vote logic → quorum lease → transport/storage interfaces
- **Verification Strategy:** Deterministic simulation; fault injection; safety/liveness tests
- Every entrypoint validates finite numbers, bounded lengths, and returns explicit typed errors rather than crashing.
