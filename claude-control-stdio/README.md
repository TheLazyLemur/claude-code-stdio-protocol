# Claude Code Session Control over Stdio

Interactive REPL demonstrating mid-session control: interrupt, model switching, permission mode changes.

## Usage

```bash
GOWORK=off go build -o control-stdio
./control-stdio
```

## Commands

| Command | Action |
|---------|--------|
| `/interrupt` | Stop current execution |
| `/model <name>` | Switch model (e.g., `sonnet`, `opus`) |
| `/mode <mode>` | Change permission mode |
| `/thinking <n>` | Set max thinking tokens (0 to clear) |
| `<text>` | Send as user message |

**Permission modes:** `default`, `acceptEdits`, `bypassPermissions`, `plan`, `dontAsk`

## Control Request Formats

### Interrupt

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {"subtype": "interrupt"}
}
```

Response: Session returns `result` with `subtype: "error_during_execution"`

### Set Model

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {
    "subtype": "set_model",
    "model": "sonnet"
  }
}
```

### Set Permission Mode

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {
    "subtype": "set_permission_mode",
    "mode": "acceptEdits"
  }
}
```

### Set Max Thinking Tokens

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {
    "subtype": "set_max_thinking_tokens",
    "max_thinking_tokens": 1000
  }
}
```

Use `null` to clear the limit.

## Control Response

Success:
```json
{
  "type": "control_response",
  "response": {
    "subtype": "success",
    "request_id": "..."
  }
}
```

Error:
```json
{
  "type": "control_response",
  "response": {
    "subtype": "error",
    "request_id": "...",
    "error": "error message"
  }
}
```
