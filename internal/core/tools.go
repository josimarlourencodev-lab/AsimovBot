package core

import (
	"encoding/json"

	"asimovbot/internal/protocol"
)

// toModelTools converte descritores em ferramentas no formato esperado pelo modelo.
func toModelTools(descriptors []protocol.ToolDescriptor) []modelTool {
	result := make([]modelTool, 0, len(descriptors))
	for _, descriptor := range descriptors {
		tool := modelTool{Type: "function"}
		tool.Function.Name = descriptor.Name
		tool.Function.Description = descriptor.Description
		tool.Function.Parameters = descriptor.Schema()
		result = append(result, tool)
	}
	return result
}

func toolResultJSON(result protocol.ToolResult) string {
	encoded, err := json.Marshal(result)
	if err != nil {
		return ""
	}
	return string(encoded)
}
