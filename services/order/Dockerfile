FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/order ./cmd/server

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/order /order
USER nonroot:nonroot
EXPOSE 9092
ENTRYPOINT ["/order"]
