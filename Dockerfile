# Build stage
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum* ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o parser \
    ./cmd/main.go

# Runtime stage
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1000 parser && \
    adduser -D -u 1000 -G parser parser

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/parser .

# Create output directory
RUN mkdir -p /app/output && \
    chown -R parser:parser /app

# Switch to non-root user
USER parser

# Expose output volume
VOLUME ["/app/output"]

# Environment variables
ENV PARSER_OUTPUT="/app/output" \
    PARSER_TIMEOUT="30s" \
    PARSER_RETRIES="3"

# Default command
ENTRYPOINT ["./parser"]
CMD ["-output", "/app/output", "-verbose"]
