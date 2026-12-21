package plugins

import (
	"testing"

	"asimovbot/internal/config"
	"asimovbot/internal/protocol"
)

func policyConfig() config.Config {
	return config.Config{ToolPolicy: config.ToolPolicy{
		Deny:          []string{"blocked"},
		Allow:         []string{"echo", "optional"},
		OptionalAllow: true,
	}}
}

func TestCanExpose(t *testing.T) {
	cfg := policyConfig()
	manifest := &OpenClawManifest{Contracts: Contracts{Tools: []string{"echo", "optional"}}}

	if !canExpose(protocol.ToolDescriptor{Name: "echo"}, manifest, cfg) {
		t.Fatal("echo deveria ser exposta")
	}
	if canExpose(protocol.ToolDescriptor{Name: "blocked"}, manifest, cfg) {
		t.Fatal("blocked não deveria ser exposta")
	}
	if canExpose(protocol.ToolDescriptor{Name: "undeclared"}, manifest, cfg) {
		t.Fatal("tool não declarada não deveria ser exposta")
	}
	if canExpose(protocol.ToolDescriptor{Name: "other"}, manifest, cfg) {
		t.Fatal("tool fora da allowlist não deveria ser exposta")
	}
}

func TestOptionalAllowCanBeDisabled(t *testing.T) {
	cfg := policyConfig()
	cfg.ToolPolicy.OptionalAllow = false
	manifest := &OpenClawManifest{Contracts: Contracts{Tools: []string{"echo", "optional"}}}
	if canExpose(protocol.ToolDescriptor{Name: "optional", Optional: true}, manifest, cfg) {
		t.Fatal("optional deveria ser bloqueada")
	}
}

func TestMCPToolName(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	name := mcpToolName("meu-server", "minha_tool", cfg)
	if name != "meu-server"+cfg.MCP.NamespaceSeparator+"minha_tool" {
		t.Fatalf("namespace inesperado: %s", name)
	}
	if sanitized := mcpToolName("a.b", "c d", cfg); sanitized == "" {
		t.Fatal("sanitização removeu tudo")
	}
	long := mcpToolName("abcdefghijklmnopqrstuvwxyz0123456789", "tool", cfg)
	if len([]rune(long)) > cfg.MCP.NameMaxChars {
		t.Fatalf("nome excedeu limite: %s", long)
	}
}
