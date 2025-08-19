# PicOS Services

A microservices architecture for the PicOS.uno operating system, providing modular system management, display serving, and unified API access.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                   Client/Browser                         │
│                        (:8890)                          │
└────────────────────────┬────────────────────────────────┘
                         │
┌────────────────────────┴────────────────────────────────┐
│                   API Gateway                           │
│                     (:8890)                             │
│  • Single entry point for all services                  │
│  • Dynamic routing with HATEOAS discovery               │
│  • CORS handling and header preservation                │
└────────┬───────────────────────────┬────────────────────┘
         │                           │
    ┌────┴─────┐              ┌──────┴──────┐
    │ System   │              │  Display    │
    │ Service  │              │  Server     │
    │ (:8090)  │              │  (:6001)    │
    └──────────┘              └─────────────┘
    • HATEOAS API             • Shell UI hosting
    • Subsystem registry      • App management
    • WiFi management         • SSE real-time updates
    • OS information          • WebSocket support*
    
    * Optional management-server integration for kiosk/signage

```

## Services

### 1. API Gateway (Port 8890)
The unified entry point that intelligently routes requests to backend services. All external access goes through this gateway.

**Key Features:**
- Dynamic service routing
- HATEOAS-compliant API forwarding
- Static file serving
- WebSocket/SSE proxying

[Full Documentation](./api-gateway/README.md)

### 2. System Service (Port 8090)
Modular system management service with pluggable subsystems for OS functionality.

**Key Features:**
- Subsystem registry with namespace-based routing
- WiFi network management (macOS)
- System information API
- Platform abstraction layer

[Full Documentation](./system-service/README.md)

### 3. Display Server (Port 6001)
Serves the PicOS Shell UI and manages display applications.

**Key Features:**
- PicOS Shell hosting
- App upload and activation
- Real-time updates via SSE
- Optional WebSocket connection to management server

[Full Documentation](./display-server/README.md)

### 4. Management Server (Optional)
Enterprise management server for kiosk and digital signage deployments.

**Note:** Not included in the default docker-compose stack but remains available for enterprise scenarios.

## Quick Start

### Using Docker Compose (Recommended)

```bash
# Start all services
docker-compose up

# Start in background
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

### Access Points

Once running, access the system at:
- **PicOS Shell UI**: http://localhost:8890/display
- **API Gateway**: http://localhost:8890
- **System API**: http://localhost:8890/api
- **Health Check**: http://localhost:8890/health

### Development Mode

For local development without Docker:

```bash
# Terminal 1 - System Service
cd system-service
go run main.go -port 8090

# Terminal 2 - Display Server  
cd display-server
PORT=6001 go run main.go

# Terminal 3 - API Gateway
cd api-gateway
go run main.go -config config.yaml
```

## API Structure

The system follows HATEOAS principles for API discovery:

```bash
# Discover available APIs
curl http://localhost:8890/api

# Explore system namespace
curl http://localhost:8890/api/sys

# Access WiFi subsystem (macOS only)
curl http://localhost:8890/api/sys/network/wifi/v1.0/current
```

## Docker Compose Configuration

The `docker-compose.yml` orchestrates three services:

```yaml
services:
  api-gateway:     # Port 8890 - Main entry point
  system-service:  # Port 8090 - System management
  display-server:  # Port 6001 - UI and apps
```

Key features:
- Automatic service discovery
- Health checks for all services
- Shared Docker network
- Volume mounting for shell applications
- Automatic shell activation on startup

## Shell Applications

The display server automatically mounts and activates the PicOS shell from `../picos-shell-example/src/`. This includes:
- Window manager
- System tray with WiFi menu
- Application launcher
- Desktop environment

## Troubleshooting

### Services Won't Start

```bash
# Check if ports are in use
lsof -i :8890
lsof -i :8090  
lsof -i :6001

# View service logs
docker-compose logs api-gateway
docker-compose logs system-service
docker-compose logs display-server
```

### WiFi Not Working

The WiFi subsystem only works on macOS. In Docker/Linux environments, it returns mock data:
- Network: "PicOS-Network"
- Signal: -50 dBm

### API Gateway 404 Errors

Ensure all services are healthy:
```bash
curl http://localhost:8890/health
curl http://localhost:8890/api/gateway/services
```

### SSE/WebSocket Issues

Check that display-server is running and accessible:
```bash
curl http://localhost:6001/api/events
```

## Architecture Principles

1. **HATEOAS**: All APIs are discoverable through hypermedia links
2. **Microservices**: Each service has a single responsibility
3. **Platform Abstraction**: OS-specific implementations behind interfaces
4. **Single Entry Point**: All external access through API Gateway
5. **Real-time Updates**: SSE for UI updates, WebSocket for management

## Development Guidelines

### Adding a New Service

1. Create service directory and implementation
2. Add to `docker-compose.yml`
3. Configure routing in `api-gateway/config.docker.yaml`
4. Update this README

### Adding a System Subsystem

1. Implement the subsystem interface in `system-service/subsystems/`
2. Register in `system-service/main.go`
3. Follow namespace pattern: `sys.category.feature`
4. Version your API (e.g., `v1.0`)

## Platform Support

| Feature | macOS | Linux | Windows | Docker |
|---------|-------|-------|---------|---------|
| API Gateway | ✅ | ✅ | ✅ | ✅ |
| System Service | ✅ | ⚠️ | ❌ | ✅ |
| Display Server | ✅ | ✅ | ✅ | ✅ |
| WiFi Subsystem | ✅ | ❌ | ❌ | ❌* |

*Returns mock data in Docker

## License

Part of the PicOS.uno project