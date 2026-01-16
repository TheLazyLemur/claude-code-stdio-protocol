// Demo: Claude Code hook handling via stdio
//
// Hooks are registered in the initialize request and invoked via hook_callback
// control requests. This example registers PreToolUse and PostToolUse hooks.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/google/uuid"
)

func main() {
	prompt := "create a file at /tmp/hooks-test.txt with 'hello from hooks'"
	if len(os.Args) > 1 {
		prompt = os.Args[1]
	}

	cmd := exec.Command("claude", "-p",
		"--verbose",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--permission-prompt-tool", "stdio",
	)

	stdin, _ := cmd.StdinPipe()
	stdout, _ := cmd.StdoutPipe()
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to start: %v\n", err)
		os.Exit(1)
	}

	sendInit(stdin)
	sendUserMessage(stdin, prompt)
	handleMessages(stdout, stdin)
	cmd.Wait()
}

func sendInit(stdin io.Writer) {
	// Register hooks with callback IDs we'll handle
	req := map[string]any{
		"type":       "control_request",
		"request_id": uuid.New().String(),
		"request": map[string]any{
			"subtype": "initialize",
			"hooks": map[string]any{
				"PreToolUse": []map[string]any{
					{"hookCallbackIds": []string{"pre_tool"}, "timeout": 30},
				},
				"PostToolUse": []map[string]any{
					{"hookCallbackIds": []string{"post_tool"}, "timeout": 30},
				},
			},
		},
	}
	writeJSON(stdin, req)
}

func sendUserMessage(stdin io.Writer, prompt string) {
	msg := map[string]any{
		"type": "user",
		"message": map[string]any{
			"role":    "user",
			"content": prompt,
		},
		"session_id":         uuid.New().String(),
		"parent_tool_use_id": nil,
	}
	writeJSON(stdin, msg)
	fmt.Printf(">>> %s\n\n", prompt)
}

func writeJSON(w io.Writer, v any) {
	data, _ := json.Marshal(v)
	w.Write(data)
	w.Write([]byte("\n"))
}

func handleMessages(stdout io.Reader, stdin io.WriteCloser) {
	defer stdin.Close()
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		var msg map[string]any
		if json.Unmarshal(scanner.Bytes(), &msg) != nil {
			continue
		}

		switch msg["type"] {
		case "control_request":
			handleControlRequest(msg, stdin)
		case "assistant":
			printAssistant(msg)
		case "result":
			printResult(msg)
			return
		}
	}
}

func handleControlRequest(msg map[string]any, stdin io.Writer) {
	reqID, _ := msg["request_id"].(string)
	req, _ := msg["request"].(map[string]any)
	subtype, _ := req["subtype"].(string)

	switch subtype {
	case "can_use_tool":
		handlePermission(reqID, req, stdin)
	case "hook_callback":
		handleHook(reqID, req, stdin)
	}
}

func handlePermission(reqID string, req map[string]any, stdin io.Writer) {
	toolName, _ := req["tool_name"].(string)
	toolUseID, _ := req["tool_use_id"].(string)
	input, _ := req["input"].(map[string]any)

	fmt.Printf("🔐 PERMISSION %s → allow\n", toolName)

	resp := map[string]any{
		"type": "control_response",
		"response": map[string]any{
			"subtype":    "success",
			"request_id": reqID,
			"response": map[string]any{
				"behavior":     "allow",
				"toolUseID":    toolUseID,
				"updatedInput": input,
			},
		},
	}
	writeJSON(stdin, resp)
}

func handleHook(reqID string, req map[string]any, stdin io.Writer) {
	callbackID, _ := req["callback_id"].(string)
	input, _ := req["input"].(map[string]any)
	hookEvent, _ := input["hook_event_name"].(string)
	toolName, _ := input["tool_name"].(string)

	fmt.Printf("🪝 HOOK %s [%s] tool=%s\n", hookEvent, callbackID, toolName)

	// Build hook-specific response
	var hookOutput map[string]any

	switch hookEvent {
	case "PreToolUse":
		// Can modify input, allow/deny/ask, add context
		hookOutput = map[string]any{
			"hookEventName": "PreToolUse",
			// "permissionDecision": "allow", // optional: allow/deny/ask
			// "updatedInput": input["tool_input"], // optional: modify tool input
		}
	case "PostToolUse":
		// Can add context, modify MCP tool output
		hookOutput = map[string]any{
			"hookEventName":     "PostToolUse",
			"additionalContext": "Hook observed this tool execution",
		}
	}

	resp := map[string]any{
		"type": "control_response",
		"response": map[string]any{
			"subtype":    "success",
			"request_id": reqID,
			"response": map[string]any{
				"continue":           true,
				"hookSpecificOutput": hookOutput,
			},
		},
	}
	writeJSON(stdin, resp)
}

func printAssistant(msg map[string]any) {
	message, _ := msg["message"].(map[string]any)
	content, _ := message["content"].([]any)
	for _, c := range content {
		block, _ := c.(map[string]any)
		if block["type"] == "text" {
			fmt.Printf("🤖 %s\n", block["text"])
		}
	}
}

func printResult(msg map[string]any) {
	result, _ := msg["result"].(string)
	cost, _ := msg["total_cost_usd"].(float64)
	fmt.Printf("\n✓ %s (cost: $%.4f)\n", result, cost)
}
