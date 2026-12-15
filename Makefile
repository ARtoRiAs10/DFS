.PHONY: build test bench vet run-worker run-master clean
build:
	go build ./...
test:
	go test ./...
bench:
	go test -run=NONE -bench=. -benchtime=20x ./internal/master/
vet:
	go vet ./...
run-worker:
	go run ./cmd/worker
run-master:
	go run ./cmd/master
clean:
	go clean ./...
