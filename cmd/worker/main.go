package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/ARtoRiAs10/internal/worker"
	"github.com/ARtoRiAs10/proto"
	"google.golang.org/grpc"
)

func main() {
	addr := os.Getenv("WORKER_ADDR")
	if addr == "" {
		addr = ":50052"
	}
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	proto.RegisterDFSServer(s, worker.NewWorkerServer())
	fmt.Printf("Worker node running on: %s\n", addr)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
