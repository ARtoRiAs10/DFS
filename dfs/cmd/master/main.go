package main

import (
	"fmt"
	"log"
	"net"

	"github.com/ARtoRiAs10/internal/master"
	"github.com/ARtoRiAs10/proto"
	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	proto.RegisterDFSServer(s, master.NewMasterServer())

	fmt.Println("Master node running on: 50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
