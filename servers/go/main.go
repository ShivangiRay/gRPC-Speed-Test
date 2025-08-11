package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	calculatorv1 "grpc-polyglot/gen/calculator/v1"
)

type calculatorServer struct {
	calculatorv1.UnimplementedCalculatorServer
}

func (s *calculatorServer) Add(ctx context.Context, req *calculatorv1.AddRequest) (*calculatorv1.AddResponse, error) {
	result := req.GetA() + req.GetB()
	return &calculatorv1.AddResponse{Result: result}, nil
}

func (s *calculatorServer) Multiply(ctx context.Context, req *calculatorv1.MultiplyRequest) (*calculatorv1.MultiplyResponse, error) {
	result := req.GetA() * req.GetB()
	return &calculatorv1.MultiplyResponse{Result: result}, nil
}

func main() {
	addr := ":50051"
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	// Health server for Docker healthchecks
	hs := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, hs)

	calculatorv1.RegisterCalculatorServer(grpcServer, &calculatorServer{})

	fmt.Printf("Go gRPC Calculator server listening on %s\n", addr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
