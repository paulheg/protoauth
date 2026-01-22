package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	pbexample "test/gen/example/v1"
	"test/gen/example/v1/pbexampleconnect"

	"connectrpc.com/connect"
)

var _ pbexampleconnect.GreeterServiceHandler = (*connectServer)(nil)

type connectServer struct {
}

// SayHello implements [pbexampleconnect.GreeterServiceHandler].
func (c *connectServer) SayHello(ctx context.Context, req *connect.Request[pbexample.SayHelloRequest]) (*connect.Response[pbexample.SayHelloResponse], error) {
	return &connect.Response[pbexample.SayHelloResponse]{
		Msg: &pbexample.SayHelloResponse{
			Message: "Hello, " + req.Msg.Name + "!",
		},
	}, nil
}

func RunConnect() error {
	port := "8000"

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	mux := http.NewServeMux()

	pattern, handler := pbexampleconnect.NewGreeterServiceHandler(&connectServer{})
	mux.Handle(pattern, handler)

	return http.Serve(lis, mux)
}
