package plugins

import (
	"os"
	"path/filepath"
	"testing"

	"asimovbot/internal/config"
)

func testConfig(t *testing.T) config.Config {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func writeManifest(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadOpenClawManifestValidatesRequiredFields(t *testing.T) {
	cfg := testConfig(t)
	dir := t.TempDir()

	writeManifest(t, dir, "openclaw.plugin.json", `{"id":"","configSchema":{}}`)
	if _, err := loadOpenClawManifest(dir, "openclaw.plugin.json", cfg); err == nil {
		t.Fatal("id vazio deveria falhar")
	}

	writeManifest(t, dir, "openclaw.plugin.json", `{"id":"echo","configSchema":{}}`)
	if _, err := loadOpenClawManifest(dir, "openclaw.plugin.json", cfg); err != nil {
		t.Fatalf("manifesto válido falhou: %v", err)
	}

	writeManifest(t, dir, "openclaw.plugin.json", `{"id":"core","configSchema":{}}`)
	if _, err := loadOpenClawManifest(dir, "openclaw.plugin.json", cfg); err == nil {
		t.Fatal("id reservado deveria falhar")
	}
}

func TestValidateDeclaredRejectsMissingAndExtraTools(t *testing.T) {
	manifest := &OpenClawManifest{Contracts: Contracts{Tools: []string{"echo"}}}
	if err := validateDeclared([]string{"echo"}, manifest); err != nil {
		t.Fatalf("listas iguais deveriam passar: %v", err)
	}
	if err := validateDeclared(nil, manifest); err == nil {
		t.Fatal("tool declarada sem implementação deveria falhar")
	}
	if err := validateDeclared([]string{"echo", "extra"}, manifest); err == nil {
		t.Fatal("tool não declarada deveria falhar")
	}
}

func TestApplyDefaults(t *testing.T) {
	cfg := testConfig(t)
	manifest := RuntimeManifest{}
	applyDefaults(&manifest, cfg)
	if manifest.ID != cfg.Plugin.DefaultID || manifest.Kind != cfg.Plugin.KindGo {
		t.Fatalf("defaults não aplicados: %+v", manifest)
	}
	if manifest.Manifest != cfg.Plugin.OpenClawManifestFile {
		t.Fatalf("manifesto OpenClaw incorreto: %s", manifest.Manifest)
	}
}
