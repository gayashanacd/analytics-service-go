package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"analytics-service-go/analytics"

	"google.golang.org/grpc"
)

type server struct {
	analytics.UnimplementedAnalyticsServiceServer
	events []string
}

func (s *server) TrackEvent(ctx context.Context, req *analytics.EventRequest) (*analytics.EventResponse, error) {
	s.events = append(s.events, req.EventType)
	return &analytics.EventResponse{Status: "ok"}, nil
}

func (s *server) GetStats(ctx context.Context, req *analytics.StatsRequest) (*analytics.StatsResponse, error) {
	return &analytics.StatsResponse{
		TotalEvents: int32(len(s.events)),
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	analytics.RegisterAnalyticsServiceServer(grpcServer, &server{})

	fmt.Println("gRPC server running on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
