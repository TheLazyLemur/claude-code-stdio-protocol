# Claude Code Stdio Permission Handling

Demonstrates `--permission-prompt-tool stdio` - an undocumented flag that routes permission requests over stdin/stdout as JSON instead of the TUI.

## Usage

```bash
go build -o perm-stdio
./perm-stdio "your prompt here"
```

## Required Flags

```bash
claude -p \
  --verbose \
  --input-format stream-json \
  --output-format stream-json \
  --permission-prompt-tool stdio
```

## Protocol

### 1. Send Initialize

```json
{
  "type": "control_request",
  "request_id": "<uuid>",
  "request": {"subtype": "initialize"}
}
```

### 2. Send User Message

```json
{
  "type": "user",
  "message": {"role": "user", "content": "create a file..."},
  "session_id": "<uuid>",
  "parent_tool_use_id": null
}
```

### 3. Receive Permission Request

```json
{
  "type": "control_request",
  "request_id": "abc-123",
  "request": {
    "subtype": "can_use_tool",
    "tool_name": "Write",
    "tool_use_id": "toolu_xxx",
    "input": {"file_path": "/tmp/test.txt", "content": "hello"}
  }
}
```

### 4. Send Permission Response

**Allow:**
```json
{
  "type": "control_response",
  "response": {
    "subtype": "success",
    "request_id": "abc-123",
    "response": {
      "behavior": "allow",
      "toolUseID": "toolu_xxx",
      "updatedInput": {"file_path": "/tmp/test.txt", "content": "hello"}
    }
  }
}
```

**Deny:**
```json
{
  "type": "control_response",
  "response": {
    "subtype": "success",
    "request_id": "abc-123",
    "response": {
      "behavior": "deny",
      "toolUseID": "toolu_xxx",
      "message": "Not allowed"
    }
  }
}
```

### 5. Receive Result

```json
{
  "type": "result",
  "subtype": "success",
  "result": "File created.",
  "total_cost_usd": 0.024
}
```

## Notes

- `request_id` in response must match the request
- `toolUseID` must match `tool_use_id` from the request
- `updatedInput` is required for allow (pass through original input to approve as-is)
- All messages are newline-delimited JSON
