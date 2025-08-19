# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o display-server .

# Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates sqlite
RUN mkdir -p /app/data

WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/display-server .


# Create non-root user
RUN addgroup -g 1000 -S picos && \
    adduser -u 1000 -S picos -G picos && \
    chown -R picos:picos /app

USER picos

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:${SERVER_PORT:-6001}/health || exit 1

# Default environment variables
ENV SERVER_PORT=6001
ENV LOG_LEVEL=info
ENV DATABASE_PATH=/app/data/display.db

EXPOSE ${SERVER_PORT}

CMD ["./display-server"]