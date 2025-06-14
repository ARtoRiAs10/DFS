package worker

import (
	"context"
	"fmt"
	"sync"

	"github.com/ARtoRiAs10/proto"
)

type WorkerServer struct {
	proto.UnimplementedDFSServer
	store map[string][]byte
	mu    sync.Mutex
}

func NewWorkerServer() *WorkerServer {
	return &WorkerServer{
		store: make(map[string][]byte),
	}
}

func (s *WorkerServer) UploadFile(ctx context.Context, req *proto.UploadFileRequest) (*proto.UploadFileResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	fileID := fmt.Sprintf("%x", len(req.Data)) // Simple ID based on data length for demo
	s.store[fileID] = req.Data
	return &proto.UploadFileResponse{FileId: fileID}, nil
}

func (s *WorkerServer) DownloadFile(ctx context.Context, req *proto.DownloadFileRequest) (*proto.DownloadFileResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, exists := s.store[req.FileId]
	if !exists {
		return nil, fmt.Errorf("file not found")
	}
	return &proto.DownloadFileResponse{Data: data}, nil
}

func (s *WorkerServer) ListFiles(ctx context.Context, req *proto.ListFilesRequest) (*proto.ListFilesResponse, error) {
	return &proto.ListFilesResponse{}, nil // Worker doesn't handle listing
}
