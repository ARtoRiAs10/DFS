# DFS — Distributed File System in Go (gRPC master/worker)

A minimal distributed file system: a **master** node owns file metadata (ID → filename) and a **worker** node stores the bytes, talking over gRPC (protobuf API in `proto/dfs.proto`). Upload, download, and list files through the master.

## Quick start
```bash
go build ./...
WORKER_ADDR=:50052 go run ./cmd/worker &     # worker :50052
WORKER_ADDR=localhost:50052 go run ./cmd/master &   # master :50051
# or all-in-one: docker compose up --build
```
Minimal client use is in `internal/client` (`NewDFSClient("localhost:50051")` → `UploadFile`/`DownloadFile`/`ListFiles`).

## Tests & benchmarks
```bash
go test ./...        # worker collision regression + master↔worker E2E over TCP gRPC
go vet ./...
go test -run=NONE -bench=. -benchtime=20x ./internal/master/
```

## Benchmark results (measured — [BENCHMARKS.md](BENCHMARKS.md))
| Operation | Before | After |
|---|---|---|
| Master-mediated download | **always failed** (ID mismatch bug) | works (E2E-tested) |
| Same-length distinct files | **collided/overwrote** (ID = data length) | distinct UUIDs, regression-tested |
| 64 KiB upload+download round trip | unmeasurable (broken) | **~0.98 ms/op** loopback |

## What improved — X improved Y by doing Z
| X (before) | Improved Y (after) | By doing Z |
|---|---|---|
| Worker ID = `hex(len(data))`; master invented a different UUID | End-to-end file identity | Worker mints UUID per upload; master stores/returns *that* ID; download passes it back |
| Global mutex held across worker RPC | Concurrent uploads | Lock only around metadata insert |
| Hardcoded `localhost:50052` + `panic` on dial | Env-configurable topology, errors returned | `WORKER_ADDR`/`MASTER_ADDR`, constructor `(*MasterServer, error)` |
| Worker ListFiles empty stub | Real listing | Worker returns stored filename+ID entries |
| Code nested in `dfs/`, no tests/run path | Root layout, compose stack, Go test suite | Flattened (module path unchanged), `docker-compose.yml`, collision + E2E tests |

## Architecture
```mermaid
flowchart LR
  C["client (internal/client)"] -->|"gRPC :50051"| M["master<br/>metadata ID→filename"]
  M -->|"gRPC :50052 (WORKER_ADDR)"| W["worker<br/>bytes store (UUID-keyed)"]
```

## Deployment
`docker compose up --build` runs worker+master on a private network (master port published). For real clusters: TLS+auth on gRPC (see SECURITY.md gap notes), then persistence/replication.

**Roadmap (honest gaps):** on-disk worker storage, metadata persistence, replication factor >1, chunked/streaming transfers for large files, size limits, heartbeat/worker registry.

## Docs & license
[AUDIT.md](AUDIT.md) (bug post-mortem) · [BENCHMARKS.md](BENCHMARKS.md) · [SECURITY.md](SECURITY.md) (OWASP) · [CONTRIBUTING.md](CONTRIBUTING.md) · [CHANGELOG.md](CHANGELOG.md)
License: **GPL-3.0-or-later** (see [LICENSE](LICENSE)).
