package plugins

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"asimovbot/internal/collections"
	"asimovbot/internal/config"
	"asimovbot/internal/protocol"
)

// RuntimeManifest descreve como executar o adaptador Go ou MCP.
type RuntimeManifest struct {
	ID         string      `json:"id"`
	Kind       string      `json:"kind"`
	Manifest   string      `json:"manifest"`
	Command    string      `json:"command"`
	Args       []string    `json:"args"`
	Activation *Activation `json:"activation"`
}

type Activation struct {
	OnStartup bool `json:"onStartup"`
}

// OpenClawManifest é o control plane: identidade e contrato de tools.
type OpenClawManifest struct {
	ID           string                           `json:"id"`
	Name         string                           `json:"name"`
	Description  string                           `json:"description"`
	Version      string                           `json:"version"`
	Categories   []string                         `json:"categories"`
	ConfigSchema json.RawMessage                  `json:"configSchema"`
	Contracts    Contracts                        `json:"contracts"`
	ToolMetadata map[string]protocol.ToolMetadata `json:"toolMetadata"`
	Activation   *Activation                      `json:"activation"`
}

type Contracts struct {
	Tools []string `json:"tools"`
}

func loadRuntimeManifest(dir string, cfg config.Config) (RuntimeManifest, bool, error) {
	path := filepath.Join(dir, cfg.Plugin.ManifestFile)
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return RuntimeManifest{}, false, nil
		}
		return RuntimeManifest{}, false, err
	}

	var manifest RuntimeManifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		return RuntimeManifest{}, false, fmt.Errorf("manifesto de runtime: %w", err)
	}
	applyDefaults(&manifest, cfg)
	return manifest, true, nil
}

func applyDefaults(manifest *RuntimeManifest, cfg config.Config) {
	if manifest.ID == "" {
		manifest.ID = cfg.Plugin.DefaultID
	}
	if manifest.Kind == "" {
		manifest.Kind = cfg.Plugin.KindGo
	}
	if manifest.Manifest == "" {
		manifest.Manifest = cfg.Plugin.OpenClawManifestFile
	}
}

func loadOpenClawManifest(dir, name string, cfg config.Config) (*OpenClawManifest, error) {
	content, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var manifest OpenClawManifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		return nil, fmt.Errorf("manifesto OpenClaw: %w", err)
	}
	if manifest.ID == "" {
		return nil, fmt.Errorf("id obrigatório no manifesto OpenClaw")
	}
	if len(manifest.ConfigSchema) == 0 {
		return nil, fmt.Errorf("configSchema obrigatório no manifesto OpenClaw")
	}
	if collections.Contains(cfg.Plugin.ReservedIDs, manifest.ID) {
		return nil, fmt.Errorf("id reservado: %s", manifest.ID)
	}
	return &manifest, nil
}

func validateDeclared(runtimeNames []string, manifest *OpenClawManifest) error {
	if manifest == nil {
		return nil
	}
	declared := manifest.Contracts.Tools
	for _, name := range declared {
		if !collections.Contains(runtimeNames, name) {
			return fmt.Errorf("tool declarada sem implementação: %s", name)
		}
	}
	for _, name := range runtimeNames {
		if !collections.Contains(declared, name) {
			return fmt.Errorf("tool não declarada no manifesto: %s", name)
		}
	}
	return nil
}

func toolNames(descriptors []protocol.ToolDescriptor) []string {
	result := make([]string, 0, len(descriptors))
	for _, descriptor := range descriptors {
		result = append(result, descriptor.Name)
	}
	return result
}
