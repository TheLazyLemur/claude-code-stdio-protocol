# Claude Code Hook Handling via Stdio

Demonstrates hook registration and handling over stdin/stdout. Hooks let you intercept tool execution, add context, or modify behavior.

## Usage

```bash
GOWORK=off go build -o hooks-stdio
./hooks-stdio "your prompt here"
```

## Registering Hooks

Hooks are registered in the `initialize` control request:

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {
    "subtype": "initialize",
    "hooks": {
      "PreToolUse": [
        {"hookCallbackIds": ["my_pre_hook"], "timeout": 30}
      ],
      "PostToolUse": [
        {"hookCallbackIds": ["my_post_hook"], "timeout": 30}
      ]
    }
  }
}
```

Optional `matcher` field filters by tool name regex.

## Hook Callback Request

When a hook fires, CLI sends:

```json
{
  "type": "control_request",
  "request_id": "...",
  "request": {
    "subtype": "hook_callback",
    "callback_id": "my_pre_hook",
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

## Hook Response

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

## Hook Events

| Event | When | Can Do |
|-------|------|--------|
| `PreToolUse` | Before tool runs | Allow/deny/ask, modify input |
| `PostToolUse` | After tool success | Add context, modify MCP output |
| `PostToolUseFailure` | After tool error | Add context |
| `PermissionRequest` | Permission needed | Allow/deny with message |
| `UserPromptSubmit` | User sends message | Add context |
| `SessionStart` | Session begins | Add context |
| `SessionEnd` | Session ends | - |
| `SubagentStart` | Subagent spawns | Add context |
| `SubagentStop` | Subagent ends | - |
| `PreCompact` | Before compaction | - |
| `Notification` | Info notification | - |

## Hook-Specific Output Fields

**PreToolUse:**
- `permissionDecision`: `"allow"` | `"deny"` | `"ask"`
- `permissionDecisionReason`: string
- `updatedInput`: modified tool input

**PostToolUse:**
- `additionalContext`: string added to conversation
- `updatedMCPToolOutput`: modified MCP tool response

**PermissionRequest:**
- `decision.behavior`: `"allow"` | `"deny"`
- `decision.message`: denial reason
- `decision.updatedInput`: modified input
