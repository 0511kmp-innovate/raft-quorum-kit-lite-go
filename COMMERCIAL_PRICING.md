# Commercial Licensing & Bundle Options — Zero-Dep Raft Election & Quorum Lease Core

- **Suitable Users:** Distributed job schedulers, leader-election services & IoT coordinators
- **OPAL Free (Public Lite):** **$0 · 25-year term** — full verbatim OPAL licence included in `LICENSE` and `README.md` with zero public usage royalties.
- **Individual Repository (Polar.sh / Gumroad):** $4.99 USD (₹424 INR) *(One-time purchase · $0.99–$4.99 tier · 30-year license term)*
- **Industry Bundles (12 Vertical Packages):** $9.99–$39.99 one-time *(30–50 year term · $9.99–$24.99 introductory pricing; catalogue groupings with integration docs & compatibility verification)*
- **Subscriptions (Continuing Value):** Developer $4.99/mo · Professional $9.99/mo · Team $29.99/mo · Enterprise Custom *(purchased versions stay licensed for their granted term upon expiry)*
- **OPAL Premium Commercial Licensing:** OPAL Premium Developer ($9.99 · 30 yrs) · OPAL Premium Business ($29.99 · 50 yrs) · OPAL Premium Portfolio ($49.99 · 75 yrs) · OPAL Premium Enterprise & Royalty (Custom / Negotiated · 30–100 yrs) *(enforceable contract terms & IP counsel review required)*
- **ROI Benchmark:** Prevents split-brain double-execution without etcd/ZooKeeper

Partitioned nodes often increment cluster terms endlessly and disrupt healthy leaders. Teams pay $4.99 once for an I/O-agnostic, deterministic Raft + Pre-Vote quorum state machine.

## Included in Pro Edition
1. Full 45-module layered implementation (742+ lines) aligned to `Node state machine → term/vote logic → quorum lease → transport/storage interfaces`
2. Adversarial corruption, property-based invariant, concurrency/churn & 10,000-op steady-state benchmark suites
3. Multi-partition scheduler, bounded LRU/token-bucket/circuit-breaker guardrails & redacted Prometheus telemetry hooks
