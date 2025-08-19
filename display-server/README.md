# Display Server

A WebSocket-based display client that connects to the management server and serves applications on local displays.

## Features

- WebSocket connection to management server
- Real-time app download and activation
- Local app serving and display management
- RESTful API for local control
- Health monitoring and status reporting

## Quick Start

### Docker (Recommended)

```bash
# Build and run standalone
docker build -t picos-display-server .
docker run -p 6001:6001 -e REMOTE_ENDPOINT=ws://management-server:8888/api/ws -e API_KEY=display-001 picos-display-server

# Or use docker-compose from project root
cd ../..
docker-compose up display-server-1
```

### Development

```bash
# Install dependencies
go mod download

# Run tests
go test ./...

# Build and run
go build -o display-server ./cmd/server
./display-server
```

## Configuration

Environment variables:

- `SERVER_PORT`: HTTP server port (default: 6001)
- `REMOTE_ENDPOINT`: Management server WebSocket URL
- `API_KEY`: Authentication key for management server
- `DATABASE_PATH`: SQLite database path (default: /app/data/display.db)
- `LOG_LEVEL`: Logging level (debug, info, warn, error)

## API Endpoints

- `GET /`: Current app display
- `GET /health`: Health check
- `GET /status`: Server status
- `GET /apps`: List local apps
- `POST /apps/upload`: Upload app ZIP
- `POST /apps/{name}/activate`: Activate app
- `DELETE /apps/{name}`: Delete app

## WebSocket Protocol

Connects to management server via WebSocket to receive:
- Download commands (download new apps)
- Switch commands (activate different app)

Sends status updates and download completion notifications.

## Directory Structure

```
/app/
├── display-server          # Binary
├── data/                   # Data directory
│   ├── display.db         # SQLite database
│   └── apps/              # Downloaded apps
│       ├── app1/
│       └── app2/
└── demo-apps/             # Demo applications
```

## Testing

```bash
# Unit tests
go test ./internal/...

# Integration tests with management server
# (requires management server running)
curl -X POST http://localhost:8888/api/clients \
  -H "Content-Type: application/json" \
  -d '{"name": "Test Display", "api_key": "test-key"}'
```