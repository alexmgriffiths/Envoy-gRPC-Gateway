package main

import (
	"context"
	"log"
	"net"

	orderv1 "github.com/alexmgriffiths/et-order/gen/proto/order/v1"
	"google.golang.org/grpc"
)

type server struct {
	orderv1.UnimplementedOrderServiceServer
}

func (s *server) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.CreateOrderResponse, error) {
	log.Printf("[order] CreateOrder product_id=%s quantity %d", req.GetProductId(), req.GetQuantity())
	return &orderv1.CreateOrderResponse{
		OrderId: "order-123",
		Success: true,
		Message: "ok",
	}, nil
}

func (s *server) Version(ctx context.Context, req *orderv1.VersionRequest) (*orderv1.VersionResponse, error) {
	log.Printf("[order] Get Version")
	return &orderv1.VersionResponse{
		Version: "orders-v1",
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":9092")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	orderv1.RegisterOrderServiceServer(grpcServer, &server{})

	log.Println("[order] listening on :9092")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
