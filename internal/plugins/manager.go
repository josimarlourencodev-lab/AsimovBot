package plugins

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"asimovbot/internal/config"
	"asimovbot/internal/protocol"
)

// Manager carrega plugins, aplica policy e despacha chamadas de tools.
type Manager struct {
	cfg         config.Config
	providers   []*provider
	tools       map[string]*provider
	owners      map[string]string
	descriptors []protocol.ToolDescriptor
}

func NewManager(cfg config.Config) *Manager {
	return &Manager{
		cfg:    cfg,
		tools:  make(map[string]*provider),
		owners: make(map[string]string),
	}
}

func (m *Manager) Load() error {
	err := filepath.WalkDir(m.cfg.PluginDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || entry.Name() != m.cfg.Plugin.ManifestFile {
			return nil
		}
		return m.loadOne(filepath.Dir(path))
	})
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	sort.Slice(m.descriptors, func(i, j int) bool {
		return m.descriptors[i].Name < m.descriptors[j].Name
	})
	return nil
}

func (m *Manager) loadOne(dir string) error {
	runtime, found, err := loadRuntimeManifest(dir, m.cfg)
	if err != nil || !found {
		return err
	}

	openclaw, err := loadOpenClawManifest(dir, runtime.Manifest, m.cfg)
	if err != nil {
		return providerError(runtime.ID, err)
	}
	if !onStartup(runtime, openclaw) {
		return nil
	}

	command, err := resolveCommand(dir, runtime.Command, m.cfg)
	if err != nil {
		return providerError(runtime.ID, err)
	}

	provider, err := m.startProvider(runtime, command)
	if err != nil {
		return providerError(runtime.ID, err)
	}

	provider.descriptors = applyMetadata(provider.descriptors, openclaw, m.cfg)
	if err := validateDeclared(toolNames(provider.descriptors), openclaw); err != nil {
		_ = provider.Close()
		return providerError(runtime.ID, err)
	}

	m.providers = append(m.providers, provider)
	for _, descriptor := range exposedTools(provider.descriptors, openclaw, m.cfg) {
		if _, exists := m.tools[descriptor.Name]; exists {
			continue
		}
		m.tools[descriptor.Name] = provider
		m.owners[descriptor.Name] = runtime.ID
		m.descriptors = append(m.descriptors, descriptor)
	}
	return nil
}

func (m *Manager) startProvider(runtime RuntimeManifest, command string) (*provider, error) {
	if runtime.Kind == m.cfg.Plugin.KindMCP {
		return newMCPProvider(runtime, command, m.cfg)
	}
	return newGoProvider(runtime, command, m.cfg)
}

func onStartup(runtime RuntimeManifest, openclaw *OpenClawManifest) bool {
	if runtime.Activation != nil && runtime.Activation.OnStartup {
		return true
	}
	return openclaw != nil && openclaw.Activation != nil && openclaw.Activation.OnStartup
}

func (m *Manager) Tools() []protocol.ToolDescriptor {
	return append([]protocol.ToolDescriptor(nil), m.descriptors...)
}

func (m *Manager) Call(name string, arguments json.RawMessage) (protocol.ToolResult, error) {
	provider, found := m.tools[name]
	if !found {
		return protocol.ToolResult{}, &unknownTool{name: name}
	}
	return provider.call(name, arguments, m.cfg)
}

func (m *Manager) Owner(name string) string {
	return m.owners[name]
}

func (m *Manager) Close() {
	for _, provider := range m.providers {
		_ = provider.Close()
	}
}

type unknownTool struct {
	name string
}

func (e *unknownTool) Error() string {
	return "tool não encontrada: " + e.name
}
