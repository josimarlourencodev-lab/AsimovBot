package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"asimovbot/internal/config"
	"asimovbot/internal/protocol"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var request protocol.Request
		if err := json.Unmarshal(scanner.Bytes(), &request); err != nil {
			continue
		}
		switch request.Method {
		case cfg.Methods.ToolsList:
			respond(request.ID, map[string]any{"tools": tools()})
		case cfg.Methods.ToolsCall:
			respond(request.ID, call(request.Params))
		}
	}
}

func tools() []protocol.ToolDescriptor {
	return []protocol.ToolDescriptor{{
		Name:        "echo",
		Description: "Tool echo (OpenClaw)",
		Parameters:  json.RawMessage(`{"type":"object"}`),
	}}
}

func call(params any) protocol.ToolResult {
	encoded, err := json.Marshal(params)
	if err != nil {
		return protocol.ErrorResult(err.Error())
	}
	var request struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(encoded, &request); err != nil {
		return protocol.ErrorResult(err.Error())
	}
	if request.Name != tools()[0].Name {
		return protocol.ErrorResult("tool desconhecida: " + request.Name)
	}
	input, _ := request.Arguments["input"].(string)
	return protocol.TextResult(input)
}

func respond(id int, result any) {
	response := struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  any    `json:"result"`
	}{JSONRPC: "2.0", ID: id, Result: result}
	encoded, err := json.Marshal(response)
	if err != nil {
		return
	}
	fmt.Println(string(encoded))
}
