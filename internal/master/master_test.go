package master

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/ARtoRiAs10/internal/worker"
	"github.com/ARtoRiAs10/proto"
	"google.golang.org/grpc"
)

func startWorker(t *testing.T) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer()
	proto.RegisterDFSServer(s, worker.NewWorkerServer())
	go s.Serve(lis)
	t.Cleanup(s.Stop)
	return lis.Addr().String()
}

// BDD scenario (see tests/bdd/distributed_file_system.feature):
// upload two same-length files via the master, download both, list both.
func TestMasterUploadDownloadListEndToEnd(t *testing.T) {
	addr := startWorker(t)
	srv, err := NewMasterServer(addr)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	up1, err := srv.UploadFile(ctx, &proto.UploadFileRequest{Filename: "one.txt", Data: []byte("1111")})
	if err != nil {
		t.Fatal(err)
	}
	up2, err := srv.UploadFile(ctx, &proto.UploadFileRequest{Filename: "two.txt", Data: []byte("2222")})
	if err != nil {
		t.Fatal(err)
	}
	if up1.FileId == up2.FileId {
		t.Fatal("master returned colliding ids")
	}
	d1, err := srv.DownloadFile(ctx, &proto.DownloadFileRequest{FileId: up1.FileId})
	if err != nil {
		t.Fatalf("download via master failed (the original bug): %v", err)
	}
	if string(d1.Data) != "1111" || d1.Filename != "one.txt" {
		t.Fatalf("bad download: %+v", d1)
	}
	list, _ := srv.ListFiles(ctx, &proto.ListFilesRequest{})
	if len(list.Files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(list.Files))
	}
	if _, err := srv.DownloadFile(ctx, &proto.DownloadFileRequest{FileId: "nope"}); err == nil {
		t.Fatal("unknown id must error")
	}
}

func BenchmarkUploadDownload(b *testing.B) {
	lis, _ := net.Listen("tcp", "127.0.0.1:0")
	s := grpc.NewServer()
	proto.RegisterDFSServer(s, worker.NewWorkerServer())
	go s.Serve(lis)
	defer s.Stop()
	srv, _ := NewMasterServer(lis.Addr().String())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	data := make([]byte, 64*1024)
	for i := range data {
		data[i] = byte(i % 251)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := srv.UploadFile(ctx, &proto.UploadFileRequest{Filename: fmt.Sprintf("f%d", i), Data: data})
		if err != nil {
			b.Fatal(err)
		}
		if _, err := srv.DownloadFile(ctx, &proto.DownloadFileRequest{FileId: resp.FileId}); err != nil {
			b.Fatal(err)
		}
	}
}
