# Benchmarks — DFS (distributed file system)

Reproduce: `go test -run=NONE -bench=. -benchtime=20x ./internal/master/`

| Operation | Result |
|---|---|
| Upload+download round trip, 64 KiB payload, loopback gRPC (master→worker) | **980,186 ns/op (~0.98 ms)** ≈ 130 MB/s moved |
| `go build ./...` / `go vet ./...` | clean |
| Tests | worker unit (incl. collision regression) + master E2E over real TCP gRPC — all passing |

Before this pass the benchmark-relevant behaviour was *broken*, not slow: uploads
succeeded but downloads through the master always failed (ID mismatch, see AUDIT.md),
and equal-length files overwrote each other on the worker. The fix is correctness-first;
throughput matters second and is now at least measured.
