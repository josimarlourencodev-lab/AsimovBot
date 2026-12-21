package plugins

import (
	"asimovbot/internal/collections"
	"asimovbot/internal/config"
	"asimovbot/internal/protocol"
)

func exposedTools(descriptors []protocol.ToolDescriptor, manifest *OpenClawManifest, cfg config.Config) []protocol.ToolDescriptor {
	result := make([]protocol.ToolDescriptor, 0, len(descriptors))
	for _, descriptor := range descriptors {
		if canExpose(descriptor, manifest, cfg) {
			result = append(result, descriptor)
		}
	}
	return result
}

func canExpose(descriptor protocol.ToolDescriptor, manifest *OpenClawManifest, cfg config.Config) bool {
	if collections.Contains(cfg.ToolPolicy.Deny, descriptor.Name) {
		return false
	}
	if manifest != nil && !collections.Contains(manifest.Contracts.Tools, descriptor.Name) {
		return false
	}
	if len(cfg.ToolPolicy.Allow) > 0 && !collections.Contains(cfg.ToolPolicy.Allow, descriptor.Name) {
		return false
	}
	if descriptor.Optional && !cfg.ToolPolicy.OptionalAllow {
		return false
	}
	return true
}
