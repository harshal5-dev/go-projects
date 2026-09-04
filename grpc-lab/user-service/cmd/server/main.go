package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
	userv1 "user-service/gen/user/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type server struct {
	userv1.UnimplementedUserRegistryServer

	mu    sync.RWMutex
	users map[string]*userv1.User
}

func newServer() *server {
	return &server{users: make(map[string]*userv1.User)}
}

func (s *server) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	if req.GetId() == "slow" {
		time.Sleep(2 * time.Second)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[req.GetId()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "user %q not found", req.GetId())
	}

	return &userv1.GetUserResponse{User: u}, nil
}

func (s *server) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
	if req.GetFullName() == "" || req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "full_name and email are required")
	}

	id := fmt.Sprintf("u-%d", time.Now().UnixNano())
	u := &userv1.User{
		Id:            id,
		FullName:      req.GetFullName(),
		Email:         req.GetEmail(),
		CreatedAtUnix: time.Now().Unix(),
	}

	s.mu.Lock()
	s.users[id] = u
	s.mu.Unlock()

	return &userv1.CreateUserResponse{User: u}, nil
}

func main() {
	addr := flag.String("addr", "localhost:50051", "listen address")
	flag.Parse()

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	srv := grpc.NewServer()
	userv1.RegisterUserRegistryServer(srv, newServer())

	log.Printf("user-registry listening on %s", *addr)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
