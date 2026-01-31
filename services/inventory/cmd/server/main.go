package main

import (
	"context"
	"log"
	"net"

	inventoryv1 "github.com/alexmgriffiths/et-inventory/gen/proto/inventory/v1"
	"google.golang.org/grpc"
)

type server struct {
	inventoryv1.UnimplementedInventoryServiceServer
}

func (s *server) CreateInventory(ctx context.Context, req *inventoryv1.CreateInventoryRequest) (*inventoryv1.CreateInventoryResponse, error) {
	log.Printf("[inventory] CreateInventory product_id=%s quantity=%d", req.GetProductId(), req.GetQuantity())
	return &inventoryv1.CreateInventoryResponse{
		OrderId: "inv-ack-456",
		Success: true,
		Message: "ok",
	}, nil
}

func (s *server) Version(ctx context.Context, req *inventoryv1.VersionRequest) (*inventoryv1.VersionResponse, error) {
	log.Printf("[inventory] Get Version")
	return &inventoryv1.VersionResponse{
		Version: "inventory-v1",
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	inventoryv1.RegisterInventoryServiceServer(grpcServer, &server{})

	log.Println("[inventory] listening on :9090")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
