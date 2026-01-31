# Envoy gRPC Gateway Demo

A demonstration of Envoy Proxy as an API Gateway for gRPC microservices with HTTP/JSON transcoding, JWT authentication, and observability.

## Architecture

```mermaid
graph LR
    Client[Client/Browser] -->|HTTP/JSON<br/>:10000| Envoy[Envoy Proxy]
    Envoy -->|gRPC<br/>:9092| Order[Order Service]
    Envoy -->|gRPC<br/>:9090| Inventory[Inventory Service]
    Envoy -->|Metrics| Prometheus[Prometheus<br/>:9090]
    Envoy -->|Traces| Jaeger[Jaeger<br/>:16686]
    Prometheus --> Grafana[Grafana<br/>:3000]

    style Envoy fill:#4B8BBE
    style Order fill:#88C999
    style Inventory fill:#88C999
    style Prometheus fill:#E6522C
    style Grafana fill:#F46800
    style Jaeger fill:#60D0E4
```

- **Envoy Proxy** - API Gateway with gRPC-JSON transcoding, JWT auth, and routing
- **Order Service** - gRPC microservice for order management (port 9092)
- **Inventory Service** - gRPC microservice for inventory management (port 9090)
- **Prometheus** - Metrics collection
- **Grafana** - Metrics visualization
- **Jaeger** - Distributed tracing and request flow visualization

## Features

- 🔄 gRPC to REST API transcoding
- 🔐 JWT authentication with JWKS
- 📊 Prometheus metrics and Grafana dashboards
- 🔍 Distributed tracing with Jaeger
- 🚦 CORS support
- 📝 Protocol Buffers with Buf
- 📝 Protocol Buffers with Buf

## Quick Start

```bash
# Generate protobuf code and descriptor
make proto

# Start all services
make up

# Or manually
docker compose up --build
```

## API Endpoints

Base URL: `http://localhost:10000`

### Order Service

- `POST /orders` - Create order
- `GET /orders/version` - Get service version

### Inventory Service

- `POST /inventory` - Create inventory
- `GET /inventory/version` - Get service version

### Example

```bash
curl -X POST http://localhost:10000/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id": "abc-123", "quantity": 5}'
```

## Observability

- **Envoy Admin**: http://localhost:9901
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin)
- **Jaeger UI**: http://localhost:16686
- **Grafana**: http://localhost:3000 (admin/admin)

## Development

```bash
# Regenerate protos
make proto

# Clean and rebuild
docker compose down -v
make up
```

## Tech Stack

- Go 1.25
- Envoy Proxy v1.30
- Protocol Buffers (Buf)
- Docker Compose
