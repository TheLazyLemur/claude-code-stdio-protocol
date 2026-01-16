# Claude Code MCP Tools over Stdio

Demonstrates custom tool registration via SDK MCP servers. Tools are exposed to Claude without running a separate MCP server process.

## Usage

```bash
GOWORK=off go build -o mcp-stdio
./mcp-stdio "What time is it? Also, what is 42 + 17?"
```

## Output

```
>>> What time is it? Also, what is 42 + 17?

🔧 MCP [my-tools] initialize
🔧 MCP [my-tools] notifications/initialized
🔧 MCP [my-tools] tools/list
🔐 PERMISSION mcp__my-tools__get_time → allow
🔧 MCP [my-tools] tools/call
   → Thu, 15 Jan 2026 15:57:48 SAST
🔐 PERMISSION mcp__my-tools__add_numbers → allow
🔧 MCP [my-tools] tools/call
   → 42 + 17 = 59
🤖 It's 3:57 PM SAST. 42 + 17 = 59
```

## Registering SDK MCP Servers

In the `initialize` control request:

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {
    "subtype": "initialize",
    "sdkMcpServers": ["my-tools"]
  }
}
```

## MCP Message Request

CLI sends JSON-RPC requests via `mcp_message`:

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {
    "subtype": "mcp_message",
    "server_name": "my-tools",
    "message": {
      "jsonrpc": "2.0",
      "id": 1,
      "method": "tools/call",
      "params": {
        "name": "add_numbers",
        "arguments": {"a": 42, "b": 17}
      }
    }
  }
}
```

## MCP Message Response

```json
{
  "type": "control_response",
  "response": {
    "subtype": "success",
    "request_id": "...",
    "response": {
      "mcp_response": {
        "jsonrpc": "2.0",
        "id": 1,
        "result": {
          "content": [{"type": "text", "text": "59"}]
        }
      }
    }
  }
}
```

## Required MCP Methods

| Method | Purpose | Response |
|--------|---------|----------|
| `initialize` | Server handshake | `{protocolVersion, capabilities, serverInfo}` |
| `notifications/initialized` | Ack init | `{}` |
| `tools/list` | List available tools | `{tools: [...]}` |
| `tools/call` | Execute a tool | `{content: [{type, text}]}` |

## Tool Definition Format

```json
{
  "name": "add_numbers",
  "description": "Add two numbers together",
  "inputSchema": {
    "type": "object",
    "properties": {
      "a": {"type": "number", "description": "First number"},
      "b": {"type": "number", "description": "Second number"}
    },
    "required": ["a", "b"]
  }
}
```

## Tool Result Format

Success:
```json
{
  "content": [{"type": "text", "text": "result here"}]
}
```

Error:
```json
{
  "content": [{"type": "text", "text": "error message"}],
  "isError": true
}
```

## Notes

- MCP tools appear as `mcp__<server>__<tool>` (e.g., `mcp__my-tools__get_time`)
- Tools require permission approval like built-in tools
- Multiple SDK MCP servers can be registered
