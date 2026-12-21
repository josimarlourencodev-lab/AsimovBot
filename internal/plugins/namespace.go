package plugins

import (
	"fmt"
	"strings"
	"unicode"

	"asimovbot/internal/config"
)

func mcpToolName(server, tool string, cfg config.Config) string {
	separator := cfg.MCP.NamespaceSeparator
	prefix := sanitize(server, cfg)
	if len(prefix) > cfg.MCP.PrefixMaxChars {
		prefix = prefix[:cfg.MCP.PrefixMaxChars]
	}
	name := prefix + separator + sanitize(tool, cfg)
	if len(name) > cfg.MCP.NameMaxChars {
		name = name[:cfg.MCP.NameMaxChars]
	}
	if name == "" {
		name = cfg.MCP.InvalidReplacement
	}
	return name
}

func uniqueName(name string, used map[string]int) string {
	count, exists := used[name]
	if !exists {
		used[name] = 0
		return name
	}
	used[name] = count + 1
	return fmt.Sprintf("%s%d", name, used[name])
}

func sanitize(value string, cfg config.Config) string {
	var out strings.Builder
	for _, char := range value {
		if unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_' || char == '-' {
			out.WriteRune(char)
			continue
		}
		out.WriteString(cfg.MCP.InvalidReplacement)
	}
	if out.Len() == 0 {
		return cfg.MCP.InvalidReplacement
	}
	return out.String()
}
