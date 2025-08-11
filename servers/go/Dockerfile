# Build stage
FROM golang:1.23 as builder

WORKDIR /app

# Install buf, grpcurl and grpc-health-probe (CPU-architecture agnostic)
RUN go install github.com/bufbuild/buf/cmd/buf@v1.34.0 && \
    go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest && \
    go install github.com/grpc-ecosystem/grpc-health-probe@latest

COPY . .

# Generate Go stubs with buf
RUN /go/bin/buf generate

# Build server
WORKDIR /app/servers/go
RUN go mod download && go env -w GOSUMDB=off && go build -o /bin/server


# Runtime stage
FROM gcr.io/distroless/base-debian12

COPY --from=builder /bin/server /bin/server
COPY --from=builder /go/bin/grpc-health-probe /bin/grpc_health_probe

EXPOSE 50051
ENTRYPOINT ["/bin/server"]


