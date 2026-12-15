package worker

import (
	"context"
	"testing"

	"github.com/ARtoRiAs10/proto"
)

func TestSameLengthFilesDoNotCollide(t *testing.T) {
	// Regression: IDs used to be hex(len(data)) — equal-length files overwrote each other.
	w := NewWorkerServer()
	ctx := context.Background()
	a, err := w.UploadFile(ctx, &proto.UploadFileRequest{Filename: "a.txt", Data: []byte("AAAA")})
	if err != nil {
		t.Fatal(err)
	}
	b, err := w.UploadFile(ctx, &proto.UploadFileRequest{Filename: "b.txt", Data: []byte("BBBB")})
	if err != nil {
		t.Fatal(err)
	}
	if a.FileId == b.FileId {
		t.Fatalf("ids collide: %s", a.FileId)
	}
	da, _ := w.DownloadFile(ctx, &proto.DownloadFileRequest{FileId: a.FileId})
	db, _ := w.DownloadFile(ctx, &proto.DownloadFileRequest{FileId: b.FileId})
	if string(da.Data) != "AAAA" || string(db.Data) != "BBBB" {
		t.Fatalf("wrong data: %q %q", da.Data, db.Data)
	}
}

func TestWorkerListAndMissing(t *testing.T) {
	w := NewWorkerServer()
	ctx := context.Background()
	if _, err := w.UploadFile(ctx, &proto.UploadFileRequest{Filename: "", Data: []byte("x")}); err == nil {
		t.Fatal("empty filename must error")
	}
	if _, err := w.UploadFile(ctx, &proto.UploadFileRequest{Filename: "f", Data: []byte("x")}); err != nil {
		t.Fatal(err)
	}
	list, _ := w.ListFiles(ctx, &proto.ListFilesRequest{})
	if len(list.Files) != 1 || list.Files[0].Filename != "f" {
		t.Fatalf("list=%v", list.Files)
	}
	if _, err := w.DownloadFile(ctx, &proto.DownloadFileRequest{FileId: "missing"}); err == nil {
		t.Fatal("missing id must error")
	}
}
