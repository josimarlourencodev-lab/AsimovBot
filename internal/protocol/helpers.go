package protocol

import "encoding/json"

const jsonRPCVersion = "2.0"

type Request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type Notification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ToolMetadata struct {
	Optional         bool     `json:"optional,omitempty"`
	SideEffecting    bool     `json:"sideEffecting,omitempty"`
	ReplaySafe       bool     `json:"replaySafe,omitempty"`
	Loading          string   `json:"loading,omitempty"`
	WorkspaceAccess  string   `json:"workspaceAccess,omitempty"`
	PolicyOperations []string `json:"policyOperations,omitempty"`
}

func NewRequest(id int, method string, params any) Request {
	return Request{JSONRPC: jsonRPCVersion, ID: id, Method: method, Params: params}
}

func NewNotification(method string, params any) Notification {
	return Notification{JSONRPC: jsonRPCVersion, Method: method, Params: params}
}

func NewTool(name, description string, parameters json.RawMessage) ToolDescriptor {
	return ToolDescriptor{Name: name, Description: description, Parameters: parameters}
}

func NewOpenClawTool(name, description string, parameters json.RawMessage, metadata ToolMetadata) ToolDescriptor {
	return ToolDescriptor{
		Name:             name,
		Description:      description,
		Parameters:       parameters,
		Optional:         metadata.Optional,
		SideEffecting:    metadata.SideEffecting,
		ReplaySafe:       metadata.ReplaySafe,
		Loading:          metadata.Loading,
		WorkspaceAccess:  metadata.WorkspaceAccess,
		PolicyOperations: metadata.PolicyOperations,
	}
}

func TextResult(text string) ToolResult {
	return ToolResult{Content: []Content{{Type: "text", Text: text}}}
}

func ErrorResult(message string) ToolResult {
	return ToolResult{Content: []Content{{Type: "text", Text: message}}, IsError: true}
}
