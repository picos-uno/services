# API Gateway

A unified API gateway for PicOS services that provides intelligent routing, service discovery, and serves as the single entry point for all system components.

## Features

- 🚀 **Single Entry Point**: All services accessed through one gateway
- 🔄 **Dynamic Routing**: HATEOAS-compliant API routing
- 🌐 **CORS Handling**: Configurable cross-origin resource sharing
- 📊 **Service Health Monitoring**: Automatic health checks
- 🎨 **Static File Serving**: Hosts web UI and assets
- 🔌 **WebSocket/SSE Support**: Real-time communication proxying

## Architecture

```
    Client/Browser
          ↓
    API Gateway (:8890)
          ↓
    Dynamic Routing
    ├── /api/* → System Service (HATEOAS discovery)
    │   ├── /api/sys/os/* → OS Subsystem
    │   ├── /api/sys/network/* → Network Subsystems
    │   └── /api/sys/logs/* → Logging Subsystem
    ├── /display → Display Server (PicOS Shell UI)
    ├── /apps/* → Shell Applications
    ├── /assets/* → Static Assets
    └── / → Gateway Info Page
```

## Quick Start

### Docker Compose (Recommended)

```bash
# Start all services
docker-compose up

# Access the shell UI
open http://localhost:8890/display
```

### Manual Start

```bash
# Build and run
go build
./api-gateway -config config.yaml

# Or with Docker config
./api-gateway -config config.docker.yaml
```

## Configuration

The gateway uses YAML configuration files:

- `config.yaml` - Local development configuration
- `config.docker.yaml` - Docker environment configuration

### Configuration Structure

```yaml
gateway:
  port: 8890
  cors:
    enabled: true
    origins: ["*"]  # Use specific origins in production
    methods: [GET, POST, PUT, DELETE, OPTIONS]
    headers: [Content-Type, Authorization]

services:
  # Route all /api requests to system-service
  - name: system-service
    prefix: /api
    target: http://system-service:8090
    strip_prefix: false
    description: "System service with HATEOAS API"

  # Route /display to display-server UI
  - name: shell-ui
    prefix: /display
    target: http://display-server:6001
    strip_prefix: true
    description: "PicOS Shell UI"

  # Static assets routing
  - name: shell-apps
    prefix: /apps
    target: http://display-server:6001
    strip_prefix: false

static:
  enabled: true
  path: /
  directory: ./public
  index: index.html
  spa_mode: true
```

## Service Routing

### Dynamic API Routing

The gateway intelligently routes API requests to the system service, which implements HATEOAS for service discovery:

```
GET /api → Service discovery root
GET /api/sys → System namespace discovery
GET /api/sys/network/wifi/v1.0/current → WiFi subsystem endpoint
```

### Key Routes

| Path Pattern | Target | Description |
|-------------|--------|-------------|
| `/api/*` | System Service | All API calls (HATEOAS) |
| `/display` | Display Server | PicOS Shell UI |
| `/apps/*` | Display Server | Shell application modules |
| `/assets/*` | Display Server | CSS, images, fonts |
| `/api/events` | Display Server | Server-sent events |
| `/health` | Gateway | Health check endpoint |

## Gateway Endpoints

### Health & Discovery

- `GET /health` - Gateway health status
- `GET /api/gateway/info` - Gateway information and service list
- `GET /api/gateway/services` - Detailed service information with health status

### API Discovery

The gateway forwards to the system service's HATEOAS API:

```json
GET /api
{
  "_type": "discovery",
  "_self": "http://localhost:8890/api",
  "_links": [
    {
      "rel": "sys",
      "href": "/api/sys",
      "method": "GET",
      "description": "Access sys subsystems"
    }
  ]
}
```

## Integration with Services

### System Service

Routes all `/api/*` requests to the system service, which handles:
- OS information and metrics
- Network management (WiFi, Ethernet)
- System logs
- Subsystem discovery

### Display Server

Serves the PicOS Shell UI and handles:
- Shell application hosting
- Real-time updates via SSE
- Asset serving

## Development

### Adding a New Service

1. Update configuration:
```yaml
services:
  - name: new-service
    prefix: /api/new
    target: http://new-service:8080
    strip_prefix: false
```

2. Restart the gateway

### Debugging

Enable debug logging by setting environment variables:
```bash
LOG_LEVEL=debug ./api-gateway
```

### MIME Type Handling

The gateway preserves Content-Type headers from upstream services, ensuring proper MIME types for:
- JavaScript modules (`text/javascript`)
- CSS files (`text/css`)
- JSON APIs (`application/json`)
- SSE streams (`text/event-stream`)

## Docker Deployment

### Building

```bash
docker build -t picos-api-gateway .
```

### Running

```bash
docker run -p 8890:8890 \
  -v $(pwd)/config.docker.yaml:/app/config.yaml \
  picos-api-gateway
```

### Docker Compose

See `docker-compose.yml` in the parent directory for full stack deployment.

## Security Considerations

### Production Recommendations

1. **CORS**: Replace wildcard origins with specific domains
2. **TLS**: Implement HTTPS termination
3. **Authentication**: Add auth middleware for protected routes
4. **Rate Limiting**: Implement rate limiting per client
5. **Monitoring**: Add request logging and metrics

### Headers

The gateway adds/forwards these headers:
- `X-Gateway-Service`: Identifies which service handled the request
- `X-Real-IP`: Original client IP
- `X-Forwarded-For`: Proxy chain
- `X-Forwarded-Proto`: Original protocol (http/https)

## Troubleshooting

### Service Unavailable

If you see "Service unavailable" errors:
1. Check backend service is running: `docker ps`
2. Verify service health: `curl http://localhost:8890/health`
3. Check logs: `docker logs picos-api-gateway`

### CORS Issues

For CORS errors:
1. Verify CORS is enabled in configuration
2. Check allowed origins include your domain
3. Ensure required headers are in allowed list

### WebSocket/SSE Issues

For real-time communication problems:
1. Check the `/api/events` route is configured
2. Verify display server is running
3. Check browser console for connection errors

## Performance

### Optimizations

- Connection pooling for backend services
- Header-based caching directives
- Efficient request proxying with `httputil.ReverseProxy`
- Minimal middleware overhead

### Monitoring

Monitor these metrics:
- Request latency per service
- Error rates by endpoint
- Backend service health
- Active connections

## License

Part of the PicOS.uno project