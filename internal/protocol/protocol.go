package protocol

import "encoding/json"

// ToolDescriptor é a forma pública de uma ferramenta, equivalente ao
// descritor de tools do SDK do OpenClaw.
type ToolDescriptor struct {
	Name             string          `json:"name"`
	Description      string          `json:"description,omitempty"`
	Label            string          `json:"label,omitempty"`
	Parameters       json.RawMessage `json:"parameters,omitempty"`
	InputSchema      json.RawMessage `json:"inputSchema,omitempty"`
	OutputSchema     json.RawMessage `json:"outputSchema,omitempty"`
	Optional         bool            `json:"optional,omitempty"`
	SideEffecting    bool            `json:"sideEffecting,omitempty"`
	ReplaySafe       bool            `json:"replaySafe,omitempty"`
	Loading          string          `json:"loading,omitempty"`
	WorkspaceAccess  string          `json:"workspaceAccess,omitempty"`
	PolicyOperations []string        `json:"policyOperations,omitempty"`
}

// Schema normaliza os formatos OpenClaw (parameters) e MCP (inputSchema).
func (t ToolDescriptor) Schema() json.RawMessage {
	if len(t.Parameters) > 0 {
		return t.Parameters
	}
	if len(t.InputSchema) > 0 {
		return t.InputSchema
	}
	return json.RawMessage(`{"type":"object"}`)
}

type ToolCall struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

type Content struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

type ToolResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}
