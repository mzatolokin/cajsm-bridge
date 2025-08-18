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
├─ internal/jsm/
│  └─ jsm.go                   # JSM API client and integration
├─ examples/
│  └─ mapping.example.json     # mapping example
├─ local_mappers/              # local mapping configurations (gitignored)
│  └─ hetzner_integration_mapping.json
├─ go.mod
├─ README.md
└─ LICENSE
```

## Usage

```bash
# Basic usage with Hetzner (print payload only)
export HETZNER_TOKEN=your-api-token
./cajsm-bridge

# With custom mapping file
./cajsm-bridge -mapping=my-mapping.json

# Specify provider and resource kind
./cajsm-bridge -provider=hetzner -kind=servers

# Create objects in JSM
export HETZNER_TOKEN=your-api-token
export JSM_WORKSPACE=your-workspace-id
export JSM_AUTH_TOKEN=your-basic-auth-token
./cajsm-bridge -create-jsm

# Preview what would be sent to JSM (dry run)
export HETZNER_TOKEN=your-api-token
./cajsm-bridge -dry-run

# Create only the first object in JSM (for testing)
export HETZNER_TOKEN=your-api-token
export JSM_WORKSPACE=your-workspace-id
export JSM_AUTH_TOKEN=your-basic-auth-token
./cajsm-bridge -create-jsm -first-only

# Debug mode - see exact payload being sent to JSM
export HETZNER_TOKEN=your-api-token
export JSM_WORKSPACE=your-workspace-id
export JSM_AUTH_TOKEN=your-basic-auth-token
./cajsm-bridge -create-jsm -first-only -debug
```

## Configuration

### Environment Variables

- `HETZNER_TOKEN` - Hetzner Cloud API token (required)
- `HETZNER_API` - Hetzner API base URL (optional, default: https://api.hetzner.cloud/v1)
- `JSM_WORKSPACE` - JSM workspace ID (required for JSM creation)
- `JSM_AUTH_TOKEN` - JSM Basic Auth token (required for JSM creation)
- `JSM_BASE_URL` - JSM API base URL (optional, default: https://api.atlassian.com/jsm/assets/workspace)

### Command Line Flags

- `-provider` - cloud provider (default: hetzner)
- `-kind` - resource kind (default: servers)
- `-mapping` - path to mapping config file (default: examples/mapping.example.json)
- `-create-jsm` - create objects in JSM (default: false)
- `-dry-run` - preview what would be sent to JSM without actually creating objects (default: false)
- `-first-only` - create only the first object (useful for testing) (default: false)
- `-debug` - enable debug logging (shows exact payload sent to JSM) (default: false)

## Mapping

The mapping file defines how to transform cloud resource attributes into JSM asset format:

```json
{
  "schema": "Infra",
  "object_type": {
    "id": "93",
    "name": "сloudname"
  },
  "attributes": {
    "externalId": { 
      "paths": ["id"], 
      "required": true,
      "jsm_attribute_id": "186",
      "jsm_attribute_type": {
        "id": 0,
        "name": "Text"
      }
    },
    "Name": { 
      "paths": ["name"],
      "jsm_attribute_id": "391",
      "jsm_attribute_type": {
        "id": 0,
        "name": "Text"
      }
    },
    "ServerType": { 
      "paths": ["server_type.name", "server_type"],
      "jsm_attribute_id": "392",
      "jsm_attribute_type": {
        "id": 0,
        "name": "Text"
      }
    },
    "Status": { 
      "paths": ["status"],
      "jsm_attribute_id": "393",
      "jsm_attribute_type": {
        "id": 0,
        "name": "Text"
      }
    },
    "Description": {
      "template": "Server {{name}} @ {{datacenter.location.name}} (type: {{server_type.name}})",
      "default": "N/A",
      "jsm_attribute_id": "400",
      "jsm_attribute_type": {
        "id": 0,
        "name": "Text"
      }
    }
  }
}
```

### Mapping Features

- **object_type**: JSM object type configuration with ID and name
- **jsm_attribute_id**: JSM attribute ID for each field
- **jsm_attribute_type**: **REQUIRED** - JSM attribute type configuration (ID and name) for proper data conversion and validation
- **Paths**: Extract values from nested JSON paths
- **Templates**: Use Go template syntax with `{{path}}` placeholders
- **Defaults**: Provide fallback values when paths are empty
- **Required**: Mark attributes as mandatory
- **Stringify JSON**: Convert complex objects to JSON strings

### Supported JSM Attribute Types

**IMPORTANT**: The `jsm_attribute_type` field is **REQUIRED** for each attribute in the mapping.

- **Text** (id: 0) - String values
- **Integer** (id: 1) - Numeric values  
- **IP Address** (id: 11) - IPv4 address validation

**Example of required field:**
```json
"jsm_attribute_type": {
  "id": 0,
  "name": "Text"
}
```

**To check available attribute types for your JSM workspace:**

```bash
curl --request GET \
  --url 'https://api.atlassian.com/jsm/assets/workspace/{workspaceId}/v1/objecttype/{id}/attributes' \
  --header 'Authorization: Basic <basic_auth_token>' \
  --header 'Accept: application/json'
```

Replace `{workspaceId}` with your JSM workspace ID and `{id}` with your object type ID to get the list of available attributes and their types.

### Output Format

The tool now generates JSM API payload format:

```json
{
  "objectTypeId": "93",
  "attributes": [
    {
      "objectTypeAttributeId": "391",
      "objectAttributeValues": [
        {
          "value": "server-name"
        }
      ]
    }
  ]
}
```

## Supported Providers

### Cloud Providers

- [x] **Hetzner Cloud** - Hetzner Cloud API integration for servers and infrastructure resources

### Resource Types

- [x] **Servers** - Virtual machines and compute instances
- [ ] **Networks** - Network configurations and subnets
- [ ] **Volumes** - Storage volumes and disks

## Testing

The project includes comprehensive unit tests for all major components:

```bash
# Run all tests
make test

# Run tests with verbose output
make test-verbose

# Run tests with coverage report
make test-coverage

# Run specific package tests
make test-mapping
make test-config
make test-output
make test-httpx
make test-main
```

## License

MIT License
