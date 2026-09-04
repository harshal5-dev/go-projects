package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"
	userv1 "user-service/gen/user/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	addr := flag.String("addr", "localhost:50051", "server address")
	flag.Parse()

	if flag.NArg() < 1 {
		log.Fatalf("usage: client [-addr host:port] create <name> <email> | get <id>")
	}

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("new client: %v", err)
	}
	defer conn.Close()

	client := userv1.NewUserRegistryClient(conn)

	var err2 error
	switch flag.Arg(0) {
	case "create":
		err2 = runCreate(client, flag.Args()[1:])
	case "get":
		err2 = runGet(client, flag.Args()[1:])
	default:
		log.Fatalf("unknown command %q", flag.Arg(0))
	}

	if err2 != nil {
		log.Fatal(err2)
	}
}

func runCreate(client userv1.UserRegistryClient, args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: client create <full-name> <email>")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	resp, err := client.CreateUser(ctx, &userv1.CreateUserRequest{
		FullName: args[0],
		Email:    args[1],
	})
	if err != nil {
		return err
	}

	u := resp.GetUser()
	fmt.Printf("created: id=%s name=%q email=%s\n", u.GetId(), u.GetFullName(), u.GetEmail())
	return nil
}

func runGet(client userv1.UserRegistryClient, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: client get <id>")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	resp, err := client.GetUser(ctx, &userv1.GetUserRequest{Id: args[0]})
	if err != nil {
		st, ok := status.FromError(err)

		if !ok {
			return fmt.Errorf("non-gRPC error: %v", err)
		}

		switch st.Code() {
		case codes.NotFound:
			return fmt.Errorf("no such user (server says: %s)", st.Message())
		case codes.DeadlineExceeded:
			return fmt.Errorf("call timed out")
		default:
			return fmt.Errorf("rpc failed: code=%s msg=%s", st.Code(), st.Message())
		}
	}

	u := resp.GetUser()
	fmt.Printf("found:   id=%s name=%q email=%s created=%d\n",
		u.GetId(), u.GetFullName(), u.GetEmail(), u.GetCreatedAtUnix())
	return nil
}
