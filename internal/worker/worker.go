package worker

import (
	"context"
	"fmt"
	"sync"

	"github.com/ARtoRiAs10/proto"
	"github.com/google/uuid"
)

type storedFile struct {
	filename string
	data     []byte
}

type WorkerServer struct {
	proto.UnimplementedDFSServer
	store map[string]storedFile
	mu    sync.RWMutex
}

func NewWorkerServer() *WorkerServer {
	return &WorkerServer{store: make(map[string]storedFile)}
}

func (s *WorkerServer) UploadFile(ctx context.Context, req *proto.UploadFileRequest) (*proto.UploadFileResponse, error) {
	if req.Filename == "" {
		return nil, fmt.Errorf("filename is required")
	}
	// BUGFIX: previously the ID was hex(len(data)) — every file of the same
	// length collided/overwrote each other, and the master's own UUID never
	// matched a worker key, so downloads always failed. Workers now mint a
	// UUID per upload and keep a defensive copy of the bytes.
	fileID := uuid.New().String()
	cp := make([]byte, len(req.Data))
	copy(cp, req.Data)
	s.mu.Lock()
	s.store[fileID] = storedFile{filename: req.Filename, data: cp}
	s.mu.Unlock()
	return &proto.UploadFileResponse{FileId: fileID}, nil
}

func (s *WorkerServer) DownloadFile(ctx context.Context, req *proto.DownloadFileRequest) (*proto.DownloadFileResponse, error) {
	s.mu.RLock()
	f, exists := s.store[req.FileId]
	s.mu.RUnlock()
	if !exists {
		return nil, fmt.Errorf("file not found: %s", req.FileId)
	}
	cp := make([]byte, len(f.data))
	copy(cp, f.data)
	return &proto.DownloadFileResponse{Filename: f.filename, Data: cp}, nil
}

func (s *WorkerServer) ListFiles(ctx context.Context, req *proto.ListFilesRequest) (*proto.ListFilesResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var files []*proto.FileInfo
	for id, f := range s.store {
		files = append(files, &proto.FileInfo{FileId: id, Filename: f.filename})
	}
	return &proto.ListFilesResponse{Files: files}, nil
}
