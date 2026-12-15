package client

import (
	"context"

	"github.com/ARtoRiAs10/proto"
	"google.golang.org/grpc"
)

type DFSClient struct {
	client proto.DFSClient
	conn   *grpc.ClientConn
}

func NewDFSClient(address string) (*DFSClient, error) {
	conn, err := grpc.NewClient(address, grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	return &DFSClient{
		client: proto.NewDFSClient(conn),
		conn:   conn,
	}, nil
}

func (c *DFSClient) UploadFile(filename string, data []byte) (string, error) {
	resp, err := c.client.UploadFile(context.Background(), &proto.UploadFileRequest{
		Filename: filename,
		Data:     data,
	})
	if err != nil {
		return "", err
	}
	return resp.FileId, nil
}

func (c *DFSClient) DownloadFile(fileID string) (string, []byte, error) {
	resp, err := c.client.DownloadFile(context.Background(), &proto.DownloadFileRequest{FileId: fileID})
	if err != nil {
		return "", nil, err
	}
	return resp.Filename, resp.Data, nil
}

func (c *DFSClient) ListFiles() ([]*proto.FileInfo, error) {
	resp, err := c.client.ListFiles(context.Background(), &proto.ListFilesRequest{})
	if err != nil {
		return nil, err
	}
	return resp.Files, nil
}

func (c *DFSClient) Close() {
	c.conn.Close()
}
