// Demo: Claude Code MCP tools over stdio
//
// Register custom tools via SDK MCP server. The CLI sends JSON-RPC requests
// for tools/list and tools/call, we respond with tool definitions and results.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/google/uuid"
)

// Tool definitions exposed to Claude
var tools = []map[string]any{
	{
		"name":        "get_time",
		"description": "Get the current time",
		"inputSchema": map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
	},
	{
		"name":        "add_numbers",
		"description": "Add two numbers together",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"a": map[string]any{"type": "number", "description": "First number"},
				"b": map[string]any{"type": "number", "description": "Second number"},
			},
			"required": []string{"a", "b"},
		},
	},
}

func main() {
	prompt := "What time is it? Also, what is 42 + 17?"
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
	req := map[string]any{
		"type":       "control_request",
		"request_id": uuid.New().String(),
		"request": map[string]any{
			"subtype":       "initialize",
			"sdkMcpServers": []string{"my-tools"}, // register our MCP server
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
	case "mcp_message":
		handleMCPMessage(reqID, req, stdin)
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

func handleMCPMessage(reqID string, req map[string]any, stdin io.Writer) {
	serverName, _ := req["server_name"].(string)
	message, _ := req["message"].(map[string]any)
	method, _ := message["method"].(string)
	id := message["id"] // can be number or string

	fmt.Printf("🔧 MCP [%s] %s\n", serverName, method)

	var result any

	switch method {
	case "initialize":
		result = map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "my-tools", "version": "1.0.0"},
		}

	case "tools/list":
		result = map[string]any{"tools": tools}

	case "tools/call":
		params, _ := message["params"].(map[string]any)
		toolName, _ := params["name"].(string)
		args, _ := params["arguments"].(map[string]any)
		result = callTool(toolName, args)

	default:
		// Unknown method - return empty result
		result = map[string]any{}
	}

	resp := map[string]any{
		"type": "control_response",
		"response": map[string]any{
			"subtype":    "success",
			"request_id": reqID,
			"response": map[string]any{
				"mcp_response": map[string]any{
					"jsonrpc": "2.0",
					"id":      id,
					"result":  result,
				},
			},
		},
	}
	writeJSON(stdin, resp)
}

func callTool(name string, args map[string]any) map[string]any {
	switch name {
	case "get_time":
		now := time.Now().Format(time.RFC1123)
		fmt.Printf("   → %s\n", now)
		return map[string]any{
			"content": []map[string]any{
				{"type": "text", "text": now},
			},
		}

	case "add_numbers":
		a, _ := args["a"].(float64)
		b, _ := args["b"].(float64)
		sum := a + b
		fmt.Printf("   → %.0f + %.0f = %.0f\n", a, b, sum)
		return map[string]any{
			"content": []map[string]any{
				{"type": "text", "text": fmt.Sprintf("%.0f", sum)},
			},
		}

	default:
		return map[string]any{
			"content": []map[string]any{
				{"type": "text", "text": "Unknown tool"},
			},
			"isError": true,
		}
	}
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
