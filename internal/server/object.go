package server

import (
	"context"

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
	stream gravitypb.BucketService_DownloadObjectServer,
) error {
	return nil // TODO
}

func (s *GRPCServer) UpsertObject(
	stream gravitypb.BucketService_UpsertObjectClient,
) error {
	return nil // TODO
}
