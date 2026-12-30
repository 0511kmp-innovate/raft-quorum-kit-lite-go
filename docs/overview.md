# Overview — Zero-Dep Raft Election & Quorum Lease Core

- **Suitable Users:** Distributed job schedulers, leader-election services & IoT coordinators
- **Pain Point:** Running ZooKeeper or etcd just to elect a single leader wastes ops overhead, while naive heartbeats split-brain.
- **Pipeline:** Node state machine → term/vote logic → quorum lease → transport/storage interfaces
- **ROI Benchmark:** Prevents split-brain double-execution without etcd/ZooKeeper
