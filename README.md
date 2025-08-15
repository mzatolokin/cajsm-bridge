# CAJSM Bridge

Bridge for synchronizing cloud resources with JSM (Jira Service Management).

## Project Structure

```
├─ cmd/cajsm-bridge/
│  └─ main.go                  # CLI: flag parsing, provider selection, pipeline
├─ internal/config/
│  └─ config.go                # flags/env -> Config
├─ internal/provider/          # provider interface + implementations
│  ├─ provider.go              # interfaces and types
│  └─ hetzner/
│     └─ hetzner.go            # Provider implementation for Hetzner
├─ internal/mapping/
│  └─ mapping.go               # loading mapping.json and building attributes
├─ internal/httpx/
│  └─ httpx.go                 # http client with retry/backoff
├─ internal/output/
│  └─ stdout.go                # just JSON printing for now, will add JSM sink later
├─ internal/types/
│  └─ types.go                 # common data types
├─ examples/
│  └─ mapping.example.json     # mapping example
├─ go.mod
├─ README.md
└─ LICENSE
```

## Usage

```bash
# Basic usage with Hetzner
export HETZNER_TOKEN=your-api-token
./cajsm-bridge

# With custom mapping file
./cajsm-bridge -mapping=my-mapping.json

# Specify provider and resource kind
./cajsm-bridge -provider=hetzner -kind=servers
```

## Configuration

### Environment Variables

- `HETZNER_TOKEN` - Hetzner Cloud API token (required)
- `HETZNER_API` - Hetzner API base URL (optional, default: https://api.hetzner.cloud/v1)

### Command Line Flags

- `-provider` - cloud provider (default: hetzner)
- `-kind` - resource kind (default: servers)
- `-mapping` - path to mapping config file (default: examples/mapping.example.json)

## Mapping

The mapping file defines how to transform cloud resource attributes into JSM asset format:

```json
{
  "schema": "Infra",
  "server_object_type": "Server",
  "attributes": {
    "externalId": { "paths": ["id"], "required": true },
    "Name": { "paths": ["name"] },
    "ServerType": { "paths": ["server_type.name", "server_type"] },
    "Status": { "paths": ["status"] },
    "Location": { "paths": ["datacenter.location.name"] },
    "IPv4": { "paths": ["public_net.ipv4.ip"] },
    "Description": {
      "template": "Server {{name}} @ {{datacenter.location.name}} (type: {{server_type.name}})",
      "default": "N/A"
    }
  }
}
```

### Mapping Features

- **Paths**: Extract values from nested JSON paths
- **Templates**: Use Go template syntax with `{{path}}` placeholders
- **Defaults**: Provide fallback values when paths are empty
- **Required**: Mark attributes as mandatory
- **Stringify JSON**: Convert complex objects to JSON strings

## Supported Providers

- [x] Hetzner Cloud

## License

MIT License
