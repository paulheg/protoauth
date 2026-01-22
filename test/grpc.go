package main

import (
	"context"
	"fmt"
	"log"
	"net"
	pbexample "test/gen/example/v1"

	"google.golang.org/grpc"
)

type grpcServer struct {
	pbexample.UnimplementedGreeterServiceServer
}

func (s *grpcServer) SayHello(ctx context.Context, req *pbexample.SayHelloRequest) (*pbexample.SayHelloResponse, error) {
	return &pbexample.SayHelloResponse{
		Message: "Hello, " + req.Name + "!",
	}, nil
}

func RunGrpc() error {
	port := "50051"

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	s := grpc.NewServer()
	pbexample.RegisterGreeterServiceServer(s, &grpcServer{})

	log.Printf("Starting gRPC server on :%s", port)
	if err := s.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}
