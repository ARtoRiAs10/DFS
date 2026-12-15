# AUDIT — DFS (SKILL.md Phase 0; Module B: distributed service)

Detected: **Distributed File System in Go** (gRPC master/worker, protobuf API) — not depth-first search; the name is the acronym. Nested under `dfs/` inside the repo; flattened to root (module path `github.com/ARtoRiAs10` kept so imports/proto layout unchanged).

## Critical bugs found & fixed
1. **Downloads always failed (P0)**: master minted its own UUID, stored `uuid→filename`, then asked the worker for that UUID — but the worker keyed files by `hex(len(data))`, never the master's UUID. Every master-mediated download returned "file not found".
2. **Worker ID collisions (P0)**: file ID = hex of data length ⇒ any two same-length files overwrote each other (silent data loss).
3. **Master serialised all uploads**: a global mutex was held across the worker RPC. Removed (lock now only guards the metadata map insert).
4. **Hardcoded topology + panic**: worker address `localhost:50052` baked in, `panic` on dial error. Now env-configurable (`WORKER_ADDR`, `MASTER_ADDR`/`WORKER_ADDR` listen addrs), constructor returns errors.
5. Worker `ListFiles` returned empty; now returns real entries. Defensive copies of byte slices on both stores (caller mutation can't corrupt stored data).

## Honest limitations (documented, not hidden)
In-memory only: master metadata and worker blobs vanish on restart; single worker (no replication/sharding/chunking — whole file in one gRPC message). These are next steps, listed in README roadmap; the ID-flow correctness bug above is fixed and regression-tested.

Gates: gofmt ✓ | go vet ✓ | go test ./... ✓ (worker + master E2E over TCP) | bench 0.98ms/64KiB round-trip ✓
