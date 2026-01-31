package main

import (
	"context"
	"log"
	"net"
	"os"
	"time"

	inventoryv1 "github.com/alexmgriffiths/et-inventory/gen/proto/inventory/v1"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type server struct {
	inventoryv1.UnimplementedInventoryServiceServer
}

func (s *server) CreateInventory(ctx context.Context, req *inventoryv1.CreateInventoryRequest) (*inventoryv1.CreateInventoryResponse, error) {
	tracer := otel.Tracer("inventory-service")
	ctx, span := tracer.Start(ctx, "CreateInventory")
	defer span.End()

	span.SetAttributes(
		attribute.String("product_id", req.GetProductId()),
		attribute.Int64("quantity", int64(req.GetQuantity())),
	)

	log.Printf("[inventory] CreateInventory product_id=%s quantity=%d", req.GetProductId(), req.GetQuantity())
	return &inventoryv1.CreateInventoryResponse{
		OrderId: "inv-ack-456",
		Success: true,
		Message: "ok",
	}, nil
}

func (s *server) Version(ctx context.Context, req *inventoryv1.VersionRequest) (*inventoryv1.VersionResponse, error) {
	tracer := otel.Tracer("inventory-service")
	ctx, span := tracer.Start(ctx, "Version")
	defer span.End()

	log.Printf("[inventory] Get Version")
	version := "inventory-v1"
	span.SetAttributes(attribute.String("version", version))

	return &inventoryv1.VersionResponse{
		Version: version,
	}, nil
}

func initTracer(ctx context.Context) func() {
	jaegerEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if jaegerEndpoint == "" {
		jaegerEndpoint = "jaeger:4317"
	}

	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(jaegerEndpoint),
		otlptracegrpc.WithInsecure(),
		otlptracegrpc.WithDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
	)
	if err != nil {
		log.Fatalf("failed to create exporter: %v", err)
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String("inventory-service"),
			semconv.ServiceVersionKey.String("1.0.0"),
		),
	)
	if err != nil {
		log.Fatalf("failed to create resource: %v", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(ctx); err != nil {
			log.Printf("failed to shutdown tracer provider: %v", err)
		}
	}
}

func main() {
	ctx := context.Background()
	shutdown := initTracer(ctx)
	defer shutdown()

	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	inventoryv1.RegisterInventoryServiceServer(grpcServer, &server{})

	log.Println("[inventory] listening on :9090")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
