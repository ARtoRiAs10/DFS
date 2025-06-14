package master

import (
	"context"
	"fmt"
	"sync"

	"github.com/ARtoRiAs10/proto"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type MasterServer struct {
	proto.UnimplementedDFSServer
	metadataStore *MetadataStore
	workerConn    *grpc.ClientConn
	workerClient  proto.DFSClient
	mu            sync.Mutex
}

func NewMasterServer() *MasterServer {
	conn, err := grpc.Dial("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(fmt.Sprintf("failed to connect to worker: %v", err))
	}

	return &MasterServer{
		metadataStore: NewMetadataStore(),
		workerConn:    conn,
		workerClient:  proto.NewDFSClient(conn),
	}
}

func (s *MasterServer) UploadFile(ctx context.Context, req *proto.UploadFileRequest) (*proto.UploadFileResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	fileID := uuid.New().String()
	_, err := s.workerClient.UploadFile(ctx, req)
	if err != nil {
		return nil, err
	}

	s.metadataStore.AddFile(fileID, req.Filename)
	return &proto.UploadFileResponse{FileId: fileID}, nil
}

func (s *MasterServer) DownloadFile(ctx context.Context, req *proto.DownloadFileRequest) (*proto.DownloadFileResponse, error) {
	filename, exists := s.metadataStore.GetFile(req.FileId)
	if !exists {
		return nil, fmt.Errorf("file not found")
	}

	resp, err := s.workerClient.DownloadFile(ctx, req)
	if err != nil {
		return nil, err
	}

	return &proto.DownloadFileResponse{Filename: filename, Data: resp.Data}, nil
}

func (s *MasterServer) ListFiles(ctx context.Context, req *proto.ListFilesRequest) (*proto.ListFilesResponse, error) {
	files := s.metadataStore.ListFiles()
	var fileInfos []*proto.FileInfo

	for _, file := range files {
		fileInfos = append(fileInfos, &proto.FileInfo{
			FileId:   file.FileID,
			Filename: file.Filename,
		})
	}

	return &proto.ListFilesResponse{Files: fileInfos}, nil
}

// Metadata management

type FileMetadata struct {
	FileID   string
	Filename string
}

type MetadataStore struct {
	files map[string]string
	mu    sync.RWMutex
}

func NewMetadataStore() *MetadataStore {
	return &MetadataStore{
		files: make(map[string]string),
	}
}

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

	var files []FileMetadata
	for fileID, filename := range m.files {
		files = append(files, FileMetadata{
			FileID:   fileID,
			Filename: filename,
		})
	}
	return files
}
