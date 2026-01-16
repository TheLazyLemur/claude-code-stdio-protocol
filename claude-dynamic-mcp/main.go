// Demo: Dynamic MCP server registration mid-session
//
// Shows mcp_set_servers (add/remove servers) and mcp_status (query state).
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

var tools = []map[string]any{
	{
		"name":        "echo",
		"description": "Echo back a message",
		"inputSchema": map[string]any{
			"type":       "object",
			"properties": map[string]any{"msg": map[string]any{"type": "string"}},
			"required":   []string{"msg"},
		},
	},
}

func main() {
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

	// Initialize WITHOUT MCP servers
	sendInit(stdin)

	go func() {
		time.Sleep(500 * time.Millisecond)

		// Add MCP server dynamically
		fmt.Println("\n>>> Adding MCP server 'dynamic-tools'...")
		sendMcpSetServers(stdin, map[string]any{
			"dynamic-tools": map[string]any{"type": "sdk", "name": "dynamic-tools"},
		})

		time.Sleep(500 * time.Millisecond)

		// Query status
		fmt.Println(">>> Querying MCP status...")
		sendMcpStatus(stdin)

		time.Sleep(500 * time.Millisecond)

		// Now use the tool
		sendUserMessage(stdin, "use the echo tool to say 'hello from dynamic mcp'")
	}()

	handleMessages(stdout, stdin)
	cmd.Wait()
}

func sendInit(stdin io.Writer) {
	req := map[string]any{
		"type":       "control_request",
		"request_id": uuid.New().String(),
		"request":    map[string]any{"subtype": "initialize"},
	}
	writeJSON(stdin, req)
}

func sendMcpSetServers(stdin io.Writer, servers map[string]any) {
	req := map[string]any{
		"type":       "control_request",
		"request_id": uuid.New().String(),
		"request": map[string]any{
			"subtype": "mcp_set_servers",
			"servers": servers,
		},
	}
	writeJSON(stdin, req)
}

func sendMcpStatus(stdin io.Writer) {
	req := map[string]any{
		"type":       "control_request",
		"request_id": uuid.New().String(),
		"request":    map[string]any{"subtype": "mcp_status"},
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
	fmt.Printf(">>> %s\n", prompt)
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
		case "control_response":
			handleControlResponse(msg)
		case "assistant":
			printAssistant(msg)
		case "result":
			printResult(msg)
			return
		case "system":
			if msg["subtype"] == "init" {
				fmt.Println("✓ session ready (no MCP servers)")
			}
		}
	}
}

func handleControlResponse(msg map[string]any) {
	resp, _ := msg["response"].(map[string]any)
	inner, _ := resp["response"].(map[string]any)

	// mcp_set_servers response
	if added, ok := inner["added"]; ok {
		fmt.Printf("   added: %v, removed: %v\n", added, inner["removed"])
	}

	// mcp_status response
	if servers, ok := inner["mcpServers"]; ok {
		list, _ := servers.([]any)
		for _, s := range list {
			srv, _ := s.(map[string]any)
			fmt.Printf("   [%s] %s\n", srv["status"], srv["name"])
		}
	}
}

func handleControlRequest(msg map[string]any, stdin io.Writer) {
	reqID, _ := msg["request_id"].(string)
	req, _ := msg["request"].(map[string]any)
	subtype, _ := req["subtype"].(string)

	switch subtype {
	case "can_use_tool":
		toolName, _ := req["tool_name"].(string)
		toolUseID, _ := req["tool_use_id"].(string)
		input, _ := req["input"].(map[string]any)
		fmt.Printf("🔐 %s → allow\n", toolName)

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

	case "mcp_message":
		handleMCPMessage(reqID, req, stdin)
	}
}

func handleMCPMessage(reqID string, req map[string]any, stdin io.Writer) {
	message, _ := req["message"].(map[string]any)
	method, _ := message["method"].(string)
	id := message["id"]

	var result any

	switch method {
	case "initialize":
		result = map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "dynamic-tools", "version": "1.0.0"},
		}
	case "tools/list":
		result = map[string]any{"tools": tools}
	case "tools/call":
		params, _ := message["params"].(map[string]any)
		args, _ := params["arguments"].(map[string]any)
		msg, _ := args["msg"].(string)
		fmt.Printf("   echo: %s\n", msg)
		result = map[string]any{
			"content": []map[string]any{{"type": "text", "text": msg}},
		}
	default:
		result = map[string]any{}
	}

	resp := map[string]any{
		"type": "control_response",
		"response": map[string]any{
			"subtype":    "success",
			"request_id": reqID,
			"response": map[string]any{
				"mcp_response": map[string]any{"jsonrpc": "2.0", "id": id, "result": result},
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
	cost, _ := msg["total_cost_usd"].(float64)
	fmt.Printf("✓ done ($%.4f)\n", cost)
}
