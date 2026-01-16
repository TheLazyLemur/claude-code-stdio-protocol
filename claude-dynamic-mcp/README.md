# Dynamic MCP Server Registration

Add/remove MCP servers mid-session without restarting.

## Usage

```bash
GOWORK=off go build -o dynamic-mcp
./dynamic-mcp
```

## Output

```
✓ session ready (no MCP servers)

>>> Adding MCP server 'dynamic-tools'...
   added: [dynamic-tools], removed: []
>>> Querying MCP status...
>>> use the echo tool to say 'hello from dynamic mcp'
🔐 mcp__dynamic-tools__echo → allow
   echo: hello from dynamic mcp
🤖 Done. The echo tool returned: "hello from dynamic mcp"
```

## mcp_set_servers

Add/replace/remove servers:

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {
    "subtype": "mcp_set_servers",
    "servers": {
      "my-server": {"type": "sdk", "name": "my-server"}
    }
  }
}
```

**Response:**
```json
{
  "response": {
    "added": ["my-server"],
    "removed": [],
    "errors": {}
  }
}
```

Pass empty `servers: {}` to remove all dynamic servers.

## mcp_status

Query connection state:

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {"subtype": "mcp_status"}
}
```

**Response:**
```json
{
  "response": {
    "servers": [
      {"name": "my-server", "status": "connected", "serverInfo": {...}}
    ]
  }
}
```

Status values: `connected`, `failed`, `needs-auth`, `pending`
