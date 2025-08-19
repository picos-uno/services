# System Service

A modular system service that manages various OS subsystems through a unified REST API. Each subsystem registers itself with a namespace and version, providing a consistent interface for system management.

## Architecture

The system service follows a plugin-like architecture where subsystems:
1. Implement a common interface
2. Register with a unique namespace (e.g., `sys.network.wifi`)
3. Define their API version
4. Register their routes under `/api/{namespace}/{version}/`

### Directory Structure

```
services/system-service/
├── main.go                           # Main entry point
├── pkg/
│   ├── subsystem/
│   │   └── interface.go             # Subsystem interface definition
│   └── registry/
│       └── registry.go               # Subsystem registry
├── subsystems/
│   └── network/
│       └── wifi/
│           └── wifi.go               # WiFi subsystem implementation
└── providers/
    └── macos/
        └── networksetup.go          # macOS-specific WiFi implementation
```

## API Structure

All subsystem APIs follow the pattern where namespace dots are converted to slashes:
```
/api/{namespace-as-path}/{version}/{endpoint}
```

For example, the WiFi subsystem:
- Namespace: `sys.network.wifi` → Path: `sys/network/wifi`
- Version: `v1.0`
- Endpoints:
  - `/api/sys/network/wifi/v1.0/scan`
  - `/api/sys/network/wifi/v1.0/current`
  - `/api/sys/network/wifi/v1.0/connect`
  - `/api/sys/network/wifi/v1.0/disconnect`
  - `/api/sys/network/wifi/v1.0/capabilities`

## System Endpoints

### Health Check
```bash
GET /health
```

### List All Subsystems
```bash
GET /api/system/subsystems
```

Returns all registered subsystems with their capabilities:
```json
{
  "success": true,
  "subsystems": [
    {
      "namespace": "sys.network.wifi",
      "version": "v1.0",
      "display_name": "WiFi Network Management",
      "capabilities": {
        "enabled": true,
        "platform": "darwin",
        "provider": "networksetup",
        "features": ["scan", "connect", "disconnect"],
        "description": "WiFi network scanning and management"
      }
    }
  ]
}
```

### System Information
```bash
GET /api/system/info
```

## WiFi Subsystem API

### Scan for Networks
```bash
GET /api/sys/network/wifi/v1.0/scan
```

### Get Current Connection
```bash
GET /api/sys/network/wifi/v1.0/current
```

### Connect to Network
```bash
POST /api/sys/network/wifi/v1.0/connect
Content-Type: application/json

{
  "ssid": "NetworkName",
  "password": "password123"
}
```

### Disconnect
```bash
POST /api/sys/network/wifi/v1.0/disconnect
```

### Get Capabilities
```bash
GET /api/sys/network/wifi/v1.0/capabilities
```

## Running the Service

```bash
cd services/system-service
go mod tidy
go build -o system-service
./system-service -port 8090
```

## Adding New Subsystems

To add a new subsystem:

1. **Implement the Subsystem Interface**:
```go
type MySubsystem struct {
    // fields
}

func (s *MySubsystem) GetNamespace() string {
    return "sys.my.subsystem"
}

func (s *MySubsystem) GetVersion() string {
    return "v1.0"
}

func (s *MySubsystem) RegisterRoutes(group *echo.Group) {
    group.GET("/status", s.handleStatus)
    // Add more routes
}
// ... implement other interface methods
```

2. **Register in main.go**:
```go
func registerSubsystems(reg *registry.Registry) error {
    // ... existing subsystems
    
    mySub := subsystems.NewMySubsystem()
    if err := reg.Register(mySub); err != nil {
        return err
    }
    
    return nil
}
```

## Planned Subsystems

- `sys.network.bluetooth` - Bluetooth management
- `sys.network.ethernet` - Ethernet configuration
- `sys.display` - Display management
- `sys.audio` - Audio device management
- `sys.power` - Power management
- `sys.storage` - Storage device management
- `sys.process` - Process management
- `sys.service` - Service/daemon management

## Platform Support

Currently supported:
- macOS (WiFi via networksetup)

Planned:
- Linux (via NetworkManager, systemd, etc.)
- Windows (via Windows APIs)

## Development

The service uses:
- Echo framework for HTTP routing
- Context-based cancellation for operations
- Interface-based design for platform abstraction
- Namespace-based API organization