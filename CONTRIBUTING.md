# Contributing

```bash
go build ./... && go vet ./... && go test ./...
go test -run=NONE -bench=. ./internal/master/
make run-worker   # :50052
make run-master   # :50051, WORKER_ADDR=localhost:50052
# or: docker compose up --build
```

Rules: file identity flows worker→master (never invent IDs in the master); keep tests hermetic (ephemeral ports); proto changes need regenerated code + compat note. GPL-3.0-or-later for this repo's code.
