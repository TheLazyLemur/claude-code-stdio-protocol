// Demo: Claude Code session control over stdio
//
// Control requests: interrupt, set_model, set_permission_mode, set_max_thinking_tokens
// These modify the session mid-execution.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/google/uuid"
)

var stdinPipe io.Writer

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
	stdinPipe = stdin

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to start: %v\n", err)
		os.Exit(1)
	}

	sendInit(stdin)

	// Start reading user input in background
	go readUserInput(stdin)

	handleMessages(stdout, stdin)
	cmd.Wait()
}

func readUserInput(stdin io.Writer) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Commands: /msg <text>, /interrupt, /model <name>, /mode <mode>, /thinking <n>")
	fmt.Println("Modes: default, acceptEdits, bypassPermissions, plan, dontAsk")
	fmt.Println("")

	for {
		fmt.Print("> ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "/msg "):
			msg := strings.TrimPrefix(line, "/msg ")
			sendUserMessage(stdin, msg)

		case line == "/interrupt":
			sendInterrupt(stdin)

		case strings.HasPrefix(line, "/model "):
			model := strings.TrimPrefix(line, "/model ")
			sendSetModel(stdin, model)

		case strings.HasPrefix(line, "/mode "):
			mode := strings.TrimPrefix(line, "/mode ")
			sendSetPermissionMode(stdin, mode)

		case strings.HasPrefix(line, "/thinking "):
			var n int
			fmt.Sscanf(line, "/thinking %d", &n)
			sendSetMaxThinking(stdin, n)

		default:
			// Treat as message
			sendUserMessage(stdin, line)
		}
	}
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
	fmt.Printf(">>> %s\n", prompt)
}

func sendInterrupt(stdin io.Writer) {
	req := map[string]any{
		"type":       "control_request",
		"request_id": uuid.New().String(),
		"request":    map[string]any{"subtype": "interrupt"},
	}
	writeJSON(stdin, req)
	fmt.Println("⚡ INTERRUPT sent")
}

func sendSetModel(stdin io.Writer, model string) {
	req := map[string]any{
		"type":       "control_request",
		"request_id": uuid.New().String(),
		"request": map[string]any{
			"subtype": "set_model",
			"model":   model,
		},
	}
	writeJSON(stdin, req)
	fmt.Printf("🔄 MODEL → %s\n", model)
}

func sendSetPermissionMode(stdin io.Writer, mode string) {
	req := map[string]any{
		"type":       "control_request",
		"request_id": uuid.New().String(),
		"request": map[string]any{
			"subtype": "set_permission_mode",
			"mode":    mode,
		},
	}
	writeJSON(stdin, req)
	fmt.Printf("🔄 MODE → %s\n", mode)
}

func sendSetMaxThinking(stdin io.Writer, tokens int) {
	var val any = tokens
	if tokens <= 0 {
		val = nil // clear limit
	}
	req := map[string]any{
		"type":       "control_request",
		"request_id": uuid.New().String(),
		"request": map[string]any{
			"subtype":            "set_max_thinking_tokens",
			"max_thinking_tokens": val,
		},
	}
	writeJSON(stdin, req)
	fmt.Printf("🔄 THINKING → %v\n", val)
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
			// ack for our control requests
			resp, _ := msg["response"].(map[string]any)
			subtype, _ := resp["subtype"].(string)
			if subtype == "error" {
				errMsg, _ := resp["error"].(string)
				fmt.Printf("❌ %s\n", errMsg)
			}
		case "assistant":
			printAssistant(msg)
		case "result":
			printResult(msg)
			// Don't exit - allow more messages
		case "system":
			sub, _ := msg["subtype"].(string)
			if sub == "init" {
				fmt.Println("✓ session ready")
			}
		}
	}
}

func handleControlRequest(msg map[string]any, stdin io.Writer) {
	reqID, _ := msg["request_id"].(string)
	req, _ := msg["request"].(map[string]any)
	subtype, _ := req["subtype"].(string)

	if subtype == "can_use_tool" {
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
	subtype, _ := msg["subtype"].(string)
	cost, _ := msg["total_cost_usd"].(float64)
	fmt.Printf("━━━ %s ($%.4f) ━━━\n", subtype, cost)
}
