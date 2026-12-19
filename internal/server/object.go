package server

import (
	"context"

	"google.golang.org/grpc"

	gravitypb "github.com/vilahack/gravity/api/proto"
)

func (s *GRPCServer) ListObjects(
	_ context.Context,
	request *gravitypb.ListObjectsRequest,
) (*gravitypb.ListObjectsResponse, error) {
	return nil, nil // TODO
}

func (s *GRPCServer) DownloadObject(
	request *gravitypb.DownloadObjectRequest,
	stream grpc.ServerStreamingServer[gravitypb.DownloadObjectResponse],
) error {
	return nil // TODO
}

func (s *GRPCServer) UpsertObject(
	stream grpc.ClientStreamingServer[gravitypb.UpsertObjectRequest, gravitypb.UpsertObjectResponse],
) error {
	return nil // TODO
}
