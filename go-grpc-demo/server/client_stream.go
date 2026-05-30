package main

import (
	"io"
	"log"

	pb "github.com/harshal5-dev/go-projects/go-grpc-demo/proto"
)

func (s *HelloServer) SayHelloClientStreaming(stream pb.GreetService_SayHelloClientStreamingServer) error {
	var messages []string

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&pb.MessageList{Message: messages})
		}
		if err != nil {
			return err
		}

		log.Printf("Got request with name: %v", req.Name)
		messages = append(messages, "Hello ", req.Name)
	}
}
