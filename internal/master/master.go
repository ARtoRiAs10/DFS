package master

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/ARtoRiAs10/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type MasterServer struct {
	proto.UnimplementedDFSServer
	metadataStore *MetadataStore
	workerClient  proto.DFSClient
}

// NewMasterServer dials the worker at workerAddr (env-configurable in cmd).
// grpc dial is lazy, so a down worker surfaces as RPC errors, not a panic here.
func NewMasterServer(workerAddr string) (*MasterServer, error) {
	conn, err := grpc.Dial(workerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial worker %s: %w", workerAddr, err)
	}
	return &MasterServer{
		metadataStore: NewMetadataStore(),
		workerClient:  proto.NewDFSClient(conn),
	}, nil
}

func (s *MasterServer) UploadFile(ctx context.Context, req *proto.UploadFileRequest) (*proto.UploadFileResponse, error) {
	if req.Filename == "" {
		return nil, fmt.Errorf("filename is required")
	}
	// No lock held across the RPC (previously a global mutex serialised all uploads).
	resp, err := s.workerClient.UploadFile(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("worker upload: %w", err)
	}
	// The worker's ID is the canonical ID end-to-end (previously the master
	// invented its own UUID the worker had never stored -> downloads failed).
	s.metadataStore.AddFile(resp.FileId, req.Filename)
	return &proto.UploadFileResponse{FileId: resp.FileId}, nil
}

func (s *MasterServer) DownloadFile(ctx context.Context, req *proto.DownloadFileRequest) (*proto.DownloadFileResponse, error) {
	if _, exists := s.metadataStore.GetFile(req.FileId); !exists {
		return nil, fmt.Errorf("file not found: %s", req.FileId)
	}
	resp, err := s.workerClient.DownloadFile(ctx, &proto.DownloadFileRequest{FileId: req.FileId})
	if err != nil {
		return nil, err
	}
	return &proto.DownloadFileResponse{Filename: resp.Filename, Data: resp.Data}, nil
}

func (s *MasterServer) ListFiles(ctx context.Context, req *proto.ListFilesRequest) (*proto.ListFilesResponse, error) {
	files := s.metadataStore.ListFiles()
	fileInfos := make([]*proto.FileInfo, 0, len(files))
	for _, file := range files {
		fileInfos = append(fileInfos, &proto.FileInfo{FileId: file.FileID, Filename: file.Filename})
	}
	return &proto.ListFilesResponse{Files: fileInfos}, nil
}

type FileMetadata struct {
	FileID   string
	Filename string
}

type MetadataStore struct {
	files map[string]string
	mu    sync.RWMutex
}

func NewMetadataStore() *MetadataStore { return &MetadataStore{files: make(map[string]string)} }

func (m *MetadataStore) AddFile(fileID, filename string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.files[fileID] = filename
}

func (m *MetadataStore) GetFile(fileID string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	filename, exists := m.files[fileID]
	return filename, exists
}

func (m *MetadataStore) ListFiles() []FileMetadata {
	m.mu.RLock()
	defer m.mu.RUnlock()
	files := make([]FileMetadata, 0, len(m.files))
	for fileID, filename := range m.files {
		files = append(files, FileMetadata{FileID: fileID, Filename: filename})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Filename < files[j].Filename })
	return files
}
