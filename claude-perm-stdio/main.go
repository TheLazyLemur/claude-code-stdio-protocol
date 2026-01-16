// Demo: Claude Code stdio permission handling via --permission-prompt-tool stdio
//
// This demonstrates the undocumented flag that routes permission requests
// over stdin/stdout as JSON control messages instead of the default TUI.
//
// Protocol:
//   CLI sends:    {"type":"control_request","request_id":"...","request":{"subtype":"can_use_tool",...}}
//   We respond:   {"type":"control_response","response":{"subtype":"success","request_id":"...","response":{...}}}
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
	prompt := "create a file at /tmp/perm-stdio-test.txt with content 'hello from stdio permissions'"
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
		"request":    map[string]any{"subtype": "initialize"},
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
			handlePermission(msg, stdin)
		case "assistant":
			printAssistant(msg)
		case "result":
			printResult(msg)
			return
		}
	}
}

func handlePermission(msg map[string]any, stdin io.Writer) {
	reqID, _ := msg["request_id"].(string)
	req, _ := msg["request"].(map[string]any)
	if req["subtype"] != "can_use_tool" {
		return
	}

	toolName, _ := req["tool_name"].(string)
	toolUseID, _ := req["tool_use_id"].(string)
	input, _ := req["input"].(map[string]any)

	inputJSON, _ := json.Marshal(input)
	fmt.Printf("🔐 %s %s → allow\n", toolName, string(inputJSON))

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
