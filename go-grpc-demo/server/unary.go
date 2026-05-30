package main

import (
	"context"

	pb "github.com/harshal5-dev/go-projects/go-grpc-demo/proto"
)

func (s *HelloServer) SayHello(ctx context.Context, req *pb.NoParam) (*pb.HelloResponse, error) {
	return &pb.HelloResponse{
		Message: "Hello",
	}, nil
}
