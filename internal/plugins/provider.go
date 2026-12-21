package plugins

import (
	"encoding/json"
	"fmt"
	"sort"

	"asimovbot/internal/config"
	"asimovbot/internal/protocol"
	"asimovbot/internal/rpcline"
)

type provider struct {
	client      *rpcline.Client
	manifest    RuntimeManifest
	descriptors []protocol.ToolDescriptor
	remoteNames map[string]string
}

type toolList struct {
	Tools []protocol.ToolDescriptor `json:"tools"`
}

func newGoProvider(manifest RuntimeManifest, command string, cfg config.Config) (*provider, error) {
	client, err := rpcline.Start(command, manifest.Args)
	if err != nil {
		return nil, err
	}
	var list toolList
	if err := client.Call(cfg.Methods.ToolsList, map[string]any{}, &list); err != nil {
		_ = client.Close()
		return nil, err
	}
	return &provider{
		client:      client,
		manifest:    manifest,
		descriptors: sortedTools(list.Tools),
		remoteNames: make(map[string]string),
	}, nil
}

func newMCPProvider(manifest RuntimeManifest, command string, cfg config.Config) (*provider, error) {
	client, err := rpcline.Start(command, manifest.Args)
	if err != nil {
		return nil, err
	}
	initParams := map[string]any{
		"protocolVersion": cfg.MCP.ProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo": map[string]any{
			"name":    cfg.MCP.ClientName,
			"version": cfg.MCP.ClientVersion,
		},
	}
	if err := client.Call(cfg.Methods.Initialize, initParams, nil); err != nil {
		_ = client.Close()
		return nil, err
	}
	if err := client.Notify(cfg.Methods.InitializedNotification, map[string]any{}); err != nil {
		_ = client.Close()
		return nil, err
	}

	var list toolList
	if err := client.Call(cfg.Methods.ToolsList, map[string]any{}, &list); err != nil {
		_ = client.Close()
		return nil, err
	}

	used := make(map[string]int)
	names := make(map[string]string)
	for i := range list.Tools {
		original := list.Tools[i].Name
		list.Tools[i].Name = uniqueName(mcpToolName(manifest.ID, original, cfg), used)
		names[list.Tools[i].Name] = original
	}
	return &provider{
		client:      client,
		manifest:    manifest,
		descriptors: sortedTools(list.Tools),
		remoteNames: names,
	}, nil
}

func (p *provider) call(name string, arguments json.RawMessage, cfg config.Config) (protocol.ToolResult, error) {
	remote := name
	if mapped, ok := p.remoteNames[name]; ok {
		remote = mapped
	}
	params := map[string]any{"name": remote, "arguments": arguments}
	var result protocol.ToolResult
	if err := p.client.Call(cfg.Methods.ToolsCall, params, &result); err != nil {
		return protocol.ToolResult{}, err
	}
	if len(result.Content) == 0 {
		return protocol.TextResult(""), nil
	}
	return result, nil
}

func (p *provider) Close() error {
	return p.client.Close()
}

func sortedTools(tools []protocol.ToolDescriptor) []protocol.ToolDescriptor {
	result := append([]protocol.ToolDescriptor(nil), tools...)
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func applyMetadata(descriptors []protocol.ToolDescriptor, manifest *OpenClawManifest, cfg config.Config) []protocol.ToolDescriptor {
	result := make([]protocol.ToolDescriptor, len(descriptors))
	copy(result, descriptors)
	if manifest == nil {
		return result
	}
	for i := range result {
		metadata, exists := manifest.ToolMetadata[result[i].Name]
		if metadata.Loading == "" {
			metadata.Loading = cfg.ToolPolicy.DefaultLoading
		}
		if !exists {
			metadata.ReplaySafe = cfg.ToolPolicy.DefaultReplaySafe
		}
		result[i] = protocol.NewOpenClawTool(
			result[i].Name,
			result[i].Description,
			result[i].Schema(),
			metadata,
		)
	}
	return result
}

func providerError(id string, err error) error {
	return fmt.Errorf("plugin %s: %w", id, err)
}
