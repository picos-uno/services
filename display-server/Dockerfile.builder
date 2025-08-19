# Simple builder for cross-compilation with CGO
FROM golang:1.23-bookworm AS builder

WORKDIR /build

# Install cross-compilation tools
RUN apt-get update && apt-get install -y \
    gcc-aarch64-linux-gnu \
    gcc-x86-64-linux-gnu \
    && rm -rf /var/lib/apt/lists/*

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build arguments
ARG TARGETARCH
ARG VERSION=1.0.0

# Build the binary
RUN if [ "$TARGETARCH" = "arm64" ]; then \
        CC=aarch64-linux-gnu-gcc \
        CGO_ENABLED=1 GOOS=linux GOARCH=arm64 \
        go build -ldflags="-X main.Version=$VERSION -s -w" \
        -o display-server-debian-arm64 main.go; \
    elif [ "$TARGETARCH" = "amd64" ]; then \
        CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
        go build -ldflags="-X main.Version=$VERSION -s -w" \
        -o display-server-debian-amd64 main.go; \
    fi

# Output stage
FROM scratch AS output
COPY --from=builder /build/display-server-* /