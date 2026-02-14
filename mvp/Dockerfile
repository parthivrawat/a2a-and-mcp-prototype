# Multi-stage Dockerfile for A2A + MCP MVP server
# Stage 1: Build
FROM golang:1.23-alpine AS builder
RUN apk add --no-cache ca-certificates
WORKDIR /build

# Copy dependency files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /build/server ./cmd/server

# Stage 2: Runtime
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata wget
WORKDIR /app

# Copy binary and config from builder
COPY --from=builder /build/server .
COPY config.yaml .

# Non-root user for security
RUN adduser -D -g "" appuser
USER appuser

EXPOSE 8080

# Health check (liveness)
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD wget -q -O- http://localhost:8080/health || exit 1

ENTRYPOINT ["./server"]
CMD ["--config", "config.yaml"]
