# Changelog

## 1.1.0 — correctness fixes (the downloads-always-failed bug)
- Worker now mints a UUID per upload (was `hex(len(data))` — same-length collisions/data loss); master stores & returns the worker's ID and downloads by it (was: master's own UUID the worker never stored ⇒ every download failed).
- Master: no lock held across RPCs; worker address env-configurable; constructor returns errors instead of panicking; metadata listing sorted deterministic.
- Worker: real ListFiles, defensive copies, RWMutex.
- Tests: collision regression + master↔worker E2E over real TCP gRPC + BDD feature. Bench: 64KiB round-trip ~0.98ms. Flattened `dfs/` to root; docker-compose (master+worker) added.

## 1.0.0
- Initial master/worker gRPC DFS (upload/download/list, in-memory stores).
