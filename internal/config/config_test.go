package config

import "testing"

func TestLoadUsesEmbeddedDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen == "" || cfg.DataDir == "" || cfg.PluginDir == "" {
		t.Fatal("defaults incompletos")
	}
	if cfg.Routes.Run == "" || cfg.Methods.ToolsCall == "" {
		t.Fatal("rotas ou métodos ausentes")
	}
	if cfg.AGUI.ChunkSize <= 0 || cfg.Timeouts.RequestSeconds <= 0 {
		t.Fatal("limites inválidos")
	}
	if cfg.MCP.NamespaceSeparator == "" || cfg.MCP.NameMaxChars <= 0 {
		t.Fatal("namespace MCP incompleto")
	}
	if cfg.ToolPolicy.DefaultLoading == "" || len(cfg.Plugin.ReservedIDs) == 0 {
		t.Fatal("policy incompleta")
	}
	if cfg.Roles.User == "" || cfg.Roles.Assistant == "" {
		t.Fatal("roles ausentes")
	}
}

func TestEnvOverridesDefaults(t *testing.T) {
	t.Setenv("LISTEN", ":9999")
	t.Setenv("MAX_STEPS", "9")
	t.Setenv("EDGE_ALLOWLIST", "echo, date")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != ":9999" || cfg.MaxSteps != 9 {
		t.Fatalf("variáveis não aplicadas: %+v", cfg)
	}
	if len(cfg.EdgeAllowlist) != 2 || cfg.EdgeAllowlist[0] != "echo" {
		t.Fatalf("allowlist incorreta: %v", cfg.EdgeAllowlist)
	}
}
