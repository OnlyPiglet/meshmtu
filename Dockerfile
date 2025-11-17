# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git make

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o meshmtu cmd/meshmtu/main.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/meshmtu .

# Copy example config
COPY config.yaml.example /config.yaml.example

# Expose metrics port
EXPOSE 9100

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://localhost:9100/health || exit 1

# Run as non-root user for security (note: ICMP mode requires NET_RAW capability)
# If using ICMP, run container with: --cap-add=NET_RAW
USER nobody

ENTRYPOINT ["/app/meshmtu"]
CMD ["-config", "/config.yaml"]

