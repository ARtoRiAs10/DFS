package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/ARtoRiAs10/internal/master"
	"github.com/ARtoRiAs10/proto"
	"google.golang.org/grpc"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	addr := envOr("MASTER_ADDR", ":50051")
	workerAddr := envOr("WORKER_ADDR", "localhost:50052")
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	srv, err := master.NewMasterServer(workerAddr)
	if err != nil {
		log.Fatalf("master init: %v", err)
	}
	s := grpc.NewServer()
	proto.RegisterDFSServer(s, srv)
	fmt.Printf("Master node running on: %s (worker %s)\n", addr, workerAddr)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
