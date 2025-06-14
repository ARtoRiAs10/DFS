package main

import (
	"fmt"
	"log"
	"net"

	"github.com/ARtoRiAs10/internal/worker"
	"github.com/ARtoRiAs10/proto"
	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	proto.RegisterDFSServer(s, worker.NewWorkerServer())

	fmt.Println("Worker node running on: 50052")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
