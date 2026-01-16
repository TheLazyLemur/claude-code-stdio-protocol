# Claude Code Stdio Protocol Reference

JSON-over-stdio protocol for `claude -p --input-format stream-json --output-format stream-json`.

## Message Direction

```
Your Program ──stdin──→ Claude CLI ──stdout──→ Your Program
              (requests)            (responses)
```

---

## Stdout Message Types (CLI → You)

### `system`

Session lifecycle events.

```json
{"type": "system", "subtype": "init", "session_id": "...", "model": "...", "tools": [...], ...}
```

| subtype | when |
|---------|------|
| `init` | Session started |
| `status` | Status change (e.g., `"compacting"`) |
| `compact_boundary` | Context compaction occurred |
| `hook_response` | Hook execution result |

**init fields:** `session_id`, `model`, `tools`, `mcp_servers`, `permissionMode`, `cwd`, `claude_code_version`, `agents`, `skills`

---

### `assistant`

Model response.

```json
{
  "type": "assistant",
  "message": {
    "role": "assistant",
    "content": [
      {"type": "text", "text": "Hello"},
      {"type": "tool_use", "id": "toolu_xxx", "name": "Write", "input": {...}}
    ],
    "model": "...",
    "usage": {...}
  },
  "uuid": "...",
  "session_id": "..."
}
```

**content block types:** `text`, `tool_use`, `thinking`

---

### `user`

Echoed user message or tool result.

```json
{
  "type": "user",
  "message": {"role": "user", "content": "..."},
  "uuid": "...",
  "session_id": "..."
}
```

Tool result:
```json
{
  "type": "user",
  "message": {
    "role": "user",
    "content": [{"type": "tool_result", "tool_use_id": "toolu_xxx", "content": "..."}]
  },
  "tool_use_result": "..."
}
```

**Replayed message (resumed session):**
```json
{
  "type": "user",
  "message": {"role": "user", "content": "..."},
  "uuid": "...",
  "session_id": "...",
  "isReplay": true
}
```

When resuming a session (`--resume <id>`), the CLI replays the conversation history. Messages with `isReplay: true` are historical - don't process them as new requests. After replay completes, new messages without `isReplay` are live.

---

### `result`

Final result when turn/session completes.

**Success:**
```json
{
  "type": "result",
  "subtype": "success",
  "result": "Done.",
  "total_cost_usd": 0.05,
  "num_turns": 3,
  "duration_ms": 5000,
  "duration_api_ms": 4800,
  "is_error": false,
  "usage": {
    "input_tokens": 100,
    "output_tokens": 50,
    "cache_read_input_tokens": 0,
    "cache_creation_input_tokens": 0
  },
  "modelUsage": {
    "claude-sonnet-4-20250514": {
      "inputTokens": 100,
      "outputTokens": 50,
      "costUSD": 0.05
    }
  },
  "permission_denials": [],
  "session_id": "...",
  "uuid": "..."
}
```

**Error:**
```json
{
  "type": "result",
  "subtype": "error_during_execution",
  "is_error": true,
  "errors": ["Interrupted by user"],
  "permission_denials": [
    {
      "tool_name": "Write",
      "tool_use_id": "toolu_xxx",
      "tool_input": {"file_path": "/etc/passwd", "content": "..."}
    }
  ],
  ...
}
```

| subtype | meaning |
|---------|---------|
| `success` | Completed normally |
| `error_during_execution` | Interrupted or error |
| `error_max_turns` | Hit turn limit |
| `error_max_budget_usd` | Hit cost limit |
| `error_max_structured_output_retries` | JSON schema validation failed |

---

### `stream_event`

Partial streaming chunks (requires `--include-partial-messages`).

```json
{
  "type": "stream_event",
  "event": {"type": "content_block_delta", "delta": {"type": "text_delta", "text": "..."}},
  "uuid": "...",
  "session_id": "..."
}
```

---

### `tool_progress`

Long-running tool status.

```json
{
  "type": "tool_progress",
  "tool_use_id": "toolu_xxx",
  "tool_name": "Bash",
  "elapsed_time_seconds": 5,
  "parent_tool_use_id": null,
  "uuid": "...",
  "session_id": "..."
}
```

---

### `auth_status`

Authentication progress (API key validation, OAuth).

```json
{
  "type": "auth_status",
  "isAuthenticating": true,
  "output": ["Authenticating..."],
  "error": null,
  "uuid": "...",
  "session_id": "..."
}
```

---

### `control_request`

CLI requesting action from you.

#### `can_use_tool` (Permission Request)

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {
    "subtype": "can_use_tool",
    "tool_name": "Write",
    "tool_use_id": "toolu_xxx",
    "input": {"file_path": "/tmp/test.txt", "content": "..."},
    "permission_suggestions": [...],
    "blocked_path": "/etc/passwd",
    "decision_reason": "Path outside allowed directories",
    "agent_id": "sub-agent-123"
  }
}
```

**Response (allow):**
```json
{
  "type": "control_response",
  "response": {
    "subtype": "success",
    "request_id": "...",
    "response": {
      "behavior": "allow",
      "toolUseID": "toolu_xxx",
      "updatedInput": {...},
      "updatedPermissions": [...]
    }
  }
}
```

**Response (deny):**
```json
{
  "type": "control_response",
  "response": {
    "subtype": "success",
    "request_id": "...",
    "response": {
      "behavior": "deny",
      "toolUseID": "toolu_xxx",
      "message": "Not allowed",
      "interrupt": false
    }
  }
}
```

#### `hook_callback`

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {
    "subtype": "hook_callback",
    "callback_id": "pre_tool_1",
    "tool_use_id": "toolu_xxx",
    "input": {
      "hook_event_name": "PreToolUse",
      "tool_name": "Write",
      "tool_input": {...},
      "session_id": "...",
      "cwd": "...",
      "transcript_path": "..."
    }
  }
}
```

**Response:**
```json
{
  "type": "control_response",
  "response": {
    "subtype": "success",
    "request_id": "...",
    "response": {
      "continue": true,
      "hookSpecificOutput": {
        "hookEventName": "PreToolUse",
        "permissionDecision": "allow",
        "updatedInput": {...}
      }
    }
  }
}
```

**Hook events:** `PreToolUse`, `PostToolUse`, `PostToolUseFailure`, `PermissionRequest`, `UserPromptSubmit`, `SessionStart`, `SessionEnd`, `SubagentStart`, `SubagentStop`, `PreCompact`, `Notification`, `Stop`

---

### `control_response`

Ack for control requests you sent.

```json
{
  "type": "control_response",
  "response": {"subtype": "success", "request_id": "...", "response": {...}}
}
```

---

## Stdin Message Types (You → CLI)

### User Message

```json
{
  "type": "user",
  "message": {"role": "user", "content": "Hello"},
  "session_id": "...",
  "parent_tool_use_id": null
}
```

---

### Control Request

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {"subtype": "...", ...}
}
```

#### `initialize`

```json
{
  "subtype": "initialize",
  "hooks": {
    "PreToolUse": [{"hookCallbackIds": ["id1"], "matcher": ".*", "timeout": 30}]
  },
  "sdkMcpServers": ["my-server"],
  "systemPrompt": "...",
  "appendSystemPrompt": "...",
  "jsonSchema": {"type": "object", ...},
  "agents": {"my-agent": {"description": "...", "prompt": "..."}}
}
```

#### `interrupt`

```json
{"subtype": "interrupt"}
```

#### `set_model`

```json
{"subtype": "set_model", "model": "sonnet"}
```

#### `set_permission_mode`

```json
{"subtype": "set_permission_mode", "mode": "acceptEdits"}
```

Modes: `default`, `acceptEdits`, `bypassPermissions`, `plan`, `delegate`, `dontAsk`

#### `set_max_thinking_tokens`

```json
{"subtype": "set_max_thinking_tokens", "max_thinking_tokens": 1000}
```

Use `null` to clear limit.

#### `mcp_message`

```json
{
  "subtype": "mcp_message",
  "server_name": "my-server",
  "message": {"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {...}}
}
```

#### `mcp_set_servers`

```json
{
  "subtype": "mcp_set_servers",
  "servers": {
    "new-server": {"type": "stdio", "command": "node", "args": ["server.js"]}
  }
}
```

#### `mcp_status`

```json
{"subtype": "mcp_status"}
```

Response includes server connection states.

#### `rewind_files`

```json
{
  "subtype": "rewind_files",
  "user_message_id": "...",
  "dry_run": false
}
```

Requires `enableFileCheckpointing` option.

---

### Control Response

Reply to CLI's control requests.

```json
{
  "type": "control_response",
  "response": {
    "subtype": "success",
    "request_id": "...",
    "response": {...}
  }
}
```

---

## Required Flags

```bash
claude -p \
  --verbose \
  --input-format stream-json \
  --output-format stream-json \
  --permission-prompt-tool stdio
```

- `-p` / `--print`: Non-interactive mode
- `--verbose`: Required for stream-json output
- `--input-format stream-json`: JSON input on stdin
- `--output-format stream-json`: JSON output on stdout
- `--permission-prompt-tool stdio`: Route permissions over stdio

---

## Session Flow

```
1. Start CLI with flags
2. Send: control_request {subtype: "initialize", ...}
3. Recv: control_response (init ack)
4. Recv: system {subtype: "init", ...}
5. Send: user message
6. Recv: assistant message(s)
7. Recv: control_request {subtype: "can_use_tool", ...}  (if tool needs permission)
8. Send: control_response (allow/deny)
9. Recv: result
10. Repeat 5-9 for multi-turn
```
