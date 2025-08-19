# Display Server Makefile
# Builds binaries and prepares Debian package structure

BINARY_NAME=display-server
BUILD_DIR=build
VERSION?=1.0.0
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -s -w"

# Colors for output
RED := \033[0;31m
GREEN := \033[0;32m
YELLOW := \033[1;33m
NC := \033[0m # No Color

.PHONY: help build clean test deps

# Default target
.DEFAULT_GOAL := help

help: ## Show this help message
	@echo "$(GREEN)Display Server Build System$(NC)"
	@echo ""
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

deps: ## Download dependencies
	@echo "$(GREEN)==> Downloading dependencies$(NC)"
	@go mod download
	@go mod tidy

build: deps ## Build binary for current platform
	@echo "$(GREEN)==> Building $(BINARY_NAME)$(NC)"
	@mkdir -p $(BUILD_DIR)
	@go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "$(GREEN)✓ Built $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

build-debian-arm64: deps ## Build binary for Debian ARM64
	@echo "$(GREEN)==> Building $(BINARY_NAME) for Debian ARM64$(NC)"
	@mkdir -p $(BUILD_DIR)
	@if command -v docker >/dev/null 2>&1; then \
		echo "Using Docker for cross-compilation..."; \
		docker buildx build --platform linux/arm64 \
			--build-arg TARGETARCH=arm64 \
			--build-arg VERSION=$(VERSION) \
			-f Dockerfile.builder \
			--output type=local,dest=$(BUILD_DIR) .; \
	else \
		echo "Docker not available, attempting native build..."; \
		CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-debian-arm64 main.go; \
	fi
	@echo "$(GREEN)✓ Built $(BUILD_DIR)/$(BINARY_NAME)-debian-arm64$(NC)"

build-debian-amd64: deps ## Build binary for Debian AMD64
	@echo "$(GREEN)==> Building $(BINARY_NAME) for Debian AMD64$(NC)"
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-debian-amd64 main.go
	@echo "$(GREEN)✓ Built $(BUILD_DIR)/$(BINARY_NAME)-debian-amd64$(NC)"

# Prepare Debian package structure for build system
prepare-debian-arm64: build-debian-arm64 ## Prepare Debian package for ARM64
	@$(MAKE) _prepare-debian ARCH=arm64

prepare-debian-amd64: build-debian-amd64 ## Prepare Debian package for AMD64
	@$(MAKE) _prepare-debian ARCH=amd64

_prepare-debian: ## Internal: Prepare debian package structure
	@echo "$(GREEN)==> Preparing Debian package structure for $(ARCH)$(NC)"
	@rm -rf debian/
	@mkdir -p debian/usr/bin
	@mkdir -p debian/etc/systemd/system
	@mkdir -p debian/etc/display-server
	@mkdir -p debian/var/lib/display-server/pages
	@mkdir -p debian/DEBIAN
	
	@# Copy binary
	@cp $(BUILD_DIR)/$(BINARY_NAME)-debian-$(ARCH) debian/usr/bin/$(BINARY_NAME)
	@chmod 755 debian/usr/bin/$(BINARY_NAME)
	
	@# Create systemd service
	@echo '[Unit]' > debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'Description=picos.uno Display Server' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'After=network.target network-online.target' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'Wants=network-online.target' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo '' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo '[Service]' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'Type=simple' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'User=display' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'Group=display' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'WorkingDirectory=/var/lib/display-server' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'EnvironmentFile=/etc/display-server/config.env' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'ExecStart=/usr/bin/display-server' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'Restart=always' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'RestartSec=5' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo '' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo '# Security' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'NoNewPrivileges=true' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'PrivateTmp=true' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'ProtectSystem=strict' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'ProtectHome=true' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'ReadWritePaths=/var/lib/display-server' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo '' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo '[Install]' >> debian/etc/systemd/system/$(BINARY_NAME).service
	@echo 'WantedBy=multi-user.target' >> debian/etc/systemd/system/$(BINARY_NAME).service
	
	@# Create default config
	@echo 'SERVER_PORT=6001' > debian/etc/display-server/config.env
	@echo 'SERVER_HOST=0.0.0.0' >> debian/etc/display-server/config.env
	@echo 'DB_PATH=/var/lib/display-server/display.db' >> debian/etc/display-server/config.env
	@echo 'PAGES_DIR=/var/lib/display-server/pages' >> debian/etc/display-server/config.env
	@echo 'LOG_LEVEL=info' >> debian/etc/display-server/config.env
	@echo 'AUTO_RELOAD=true' >> debian/etc/display-server/config.env
	
	@# Create control file
	@echo 'Package: picos.uno-display-server' > debian/DEBIAN/control
	@echo 'Version: $(VERSION)' >> debian/DEBIAN/control
	@echo 'Section: web' >> debian/DEBIAN/control
	@echo 'Priority: optional' >> debian/DEBIAN/control
	@echo 'Architecture: $(ARCH)' >> debian/DEBIAN/control
	@echo 'Maintainer: Picos Uno <admin@picos.uno>' >> debian/DEBIAN/control
	@echo 'Depends: systemd, libsqlite3-0' >> debian/DEBIAN/control
	@echo 'Description: picos.uno Display Server' >> debian/DEBIAN/control
	@echo ' A Go-based display server for picos.uno system' >> debian/DEBIAN/control
	@echo ' with remote management and content display capabilities.' >> debian/DEBIAN/control
	
	@# Create postinst script
	@echo '#!/bin/bash' > debian/DEBIAN/postinst
	@echo 'set -e' >> debian/DEBIAN/postinst
	@echo '' >> debian/DEBIAN/postinst
	@echo '# Create user if not exists' >> debian/DEBIAN/postinst
	@echo 'if ! id "display" &>/dev/null; then' >> debian/DEBIAN/postinst
	@echo '    useradd --system --home-dir /var/lib/display-server --shell /bin/false display' >> debian/DEBIAN/postinst
	@echo 'fi' >> debian/DEBIAN/postinst
	@echo '' >> debian/DEBIAN/postinst
	@echo '# Create directories' >> debian/DEBIAN/postinst
	@echo 'mkdir -p /var/lib/display-server/pages' >> debian/DEBIAN/postinst
	@echo 'mkdir -p /var/log/display-server' >> debian/DEBIAN/postinst
	@echo '' >> debian/DEBIAN/postinst
	@echo '# Set ownership' >> debian/DEBIAN/postinst
	@echo 'chown -R display:display /var/lib/display-server' >> debian/DEBIAN/postinst
	@echo 'chown -R display:display /var/log/display-server' >> debian/DEBIAN/postinst
	@echo 'chown display:display /etc/display-server/config.env' >> debian/DEBIAN/postinst
	@echo '' >> debian/DEBIAN/postinst
	@echo '# Reload systemd' >> debian/DEBIAN/postinst
	@echo 'systemctl daemon-reload' >> debian/DEBIAN/postinst
	@echo '' >> debian/DEBIAN/postinst
	@echo '# Enable service' >> debian/DEBIAN/postinst
	@echo 'systemctl enable display-server.service || true' >> debian/DEBIAN/postinst
	@echo '' >> debian/DEBIAN/postinst
	@echo 'echo "Display server installed successfully!"' >> debian/DEBIAN/postinst
	@echo 'echo "To start: systemctl start display-server"' >> debian/DEBIAN/postinst
	@echo 'echo "To check status: systemctl status display-server"' >> debian/DEBIAN/postinst
	@chmod 755 debian/DEBIAN/postinst
	
	@echo "$(GREEN)✓ Debian package structure ready in debian/$(NC)"
	@echo "$(YELLOW)  Run 'dpkg-deb --build debian' to create .deb file$(NC)"

clean: ## Clean build artifacts
	@echo "$(YELLOW)==> Cleaning build artifacts$(NC)"
	@rm -rf $(BUILD_DIR) debian/ *.deb
	@go clean
	@echo "$(GREEN)✓ Clean complete$(NC)"

test: ## Run tests
	@echo "$(GREEN)==> Running tests$(NC)"
	@go test -v ./...

run: ## Run development server
	@echo "$(GREEN)==> Starting development server$(NC)"
	@go run main.go

# Build all architectures
build-all: build-debian-amd64 build-debian-arm64 ## Build for all architectures

# Prepare all debian packages
prepare-all: prepare-debian-amd64 prepare-debian-arm64 ## Prepare all Debian packages