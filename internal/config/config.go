package config

import (
	_ "embed"
	"encoding/json"
	"os"
	"strconv"
	"strings"
)

//go:embed defaults.json
var defaultsJSON []byte

// Config reúne todos os valores usados pelo gateway e pelo edge.
// Os padrões vêm de defaults.json; apenas algumas variáveis de ambiente
// podem sobrescrevê-los.
type Config struct {
	Listen           string     `json:"listen"`
	DataDir          string     `json:"data_dir"`
	PluginDir        string     `json:"plugin_dir"`
	GatewayURL       string     `json:"gateway_url"`
	NodeID           string     `json:"node_id"`
	SessionDefault   string     `json:"session_default"`
	Token            string     `json:"token"`
	MaxSteps         int        `json:"max_steps"`
	PollMS           int        `json:"poll_ms"`
	EdgeAllowlist    []string   `json:"edge_allowlist"`
	Model            Model      `json:"model"`
	Routes           Routes     `json:"routes"`
	Methods          Methods    `json:"methods"`
	MCP              MCP        `json:"mcp"`
	Plugin           Plugin     `json:"plugin"`
	ToolPolicy       ToolPolicy `json:"tool_policy"`
	Learning         Learning   `json:"learning"`
	Prompt           Prompt     `json:"prompt"`
	DataFiles        DataFiles  `json:"data_files"`
	Tasks            Tasks      `json:"tasks"`
	TaskIDPrefix     string     `json:"task_id_prefix"`
	EdgeResultSuffix string     `json:"edge_result_suffix"`
	Roles            Roles      `json:"roles"`
	Timeouts         Timeouts   `json:"timeouts"`
	AGUI             AGUI       `json:"agui"`
}

type Model struct {
	BaseURL     string  `json:"base_url"`
	APIKey      string  `json:"api_key"`
	Name        string  `json:"name"`
	ChatPath    string  `json:"chat_path"`
	AuthScheme  string  `json:"auth_scheme"`
	Temperature float64 `json:"temperature"`
	ToolChoice  string  `json:"tool_choice"`
}

type Routes struct {
	Health          string `json:"health"`
	Run             string `json:"run"`
	Tools           string `json:"tools"`
	ToolsCall       string `json:"tools_call"`
	MemoryRemember  string `json:"memory_remember"`
	MemoryRecall    string `json:"memory_recall"`
	Skills          string `json:"skills"`
	SkillsCreate    string `json:"skills_create"`
	SkillsApply     string `json:"skills_apply"`
	AGUI            string `json:"agui"`
	EdgeRegister    string `json:"edge_register"`
	EdgeTasks       string `json:"edge_tasks"`
	EdgeTasksPrefix string `json:"edge_tasks_prefix"`
	ResultPrefix    string `json:"result_prefix"`
}

type Methods struct {
	ToolsList               string `json:"tools_list"`
	ToolsCall               string `json:"tools_call"`
	Initialize              string `json:"initialize"`
	InitializedNotification string `json:"initialized_notification"`
}

type MCP struct {
	NamespaceSeparator string `json:"namespace_separator"`
	PrefixMaxChars     int    `json:"prefix_max_chars"`
	NameMaxChars       int    `json:"name_max_chars"`
	InvalidReplacement string `json:"invalid_replacement"`
	ProtocolVersion    string `json:"protocol_version"`
	ClientName         string `json:"client_name"`
	ClientVersion      string `json:"client_version"`
}

type Plugin struct {
	ManifestFile         string   `json:"manifest_file"`
	OpenClawManifestFile string   `json:"openclaw_manifest_file"`
	KindGo               string   `json:"kind_go"`
	KindMCP              string   `json:"kind_mcp"`
	DefaultID            string   `json:"default_id"`
	WindowsExtension     string   `json:"windows_extension"`
	ReservedIDs          []string `json:"reserved_ids"`
}

type ToolPolicy struct {
	Deny              []string `json:"deny"`
	Allow             []string `json:"allow"`
	OptionalAllow     bool     `json:"optional_allow"`
	DefaultLoading    string   `json:"default_loading"`
	DefaultReplaySafe bool     `json:"default_replay_safe"`
}

type Learning struct {
	MemoryLimit     int    `json:"memory_limit"`
	MinSteps        int    `json:"min_steps"`
	RepeatThreshold int    `json:"repeat_threshold"`
	ContextLimit    int    `json:"context_limit"`
	StepSeparator   string `json:"step_separator"`
	NameSeparator   string `json:"name_separator"`
	NameMaxChars    int    `json:"name_max_chars"`
	AutoPrefix      string `json:"auto_prefix"`
}

type Prompt struct {
	System       string `json:"system"`
	MemoryPrefix string `json:"memory_prefix"`
	NoSkills     string `json:"no_skills"`
	SkillsHeader string `json:"skills_header"`
	SkillBullet  string `json:"skill_bullet"`
}

type DataFiles struct {
	Memory string `json:"memory"`
	Skills string `json:"skills"`
}

type Tasks struct {
	Reserved    TaskReserved `json:"reserved"`
	DefaultKind string       `json:"default_kind"`
	Pending     string       `json:"pending"`
	Running     string       `json:"running"`
	Done        string       `json:"done"`
	Failed      string       `json:"failed"`
}

type TaskReserved struct {
	LocalInfo string `json:"local_info"`
	LocalExec string `json:"local_exec"`
}

type Roles struct {
	User      string `json:"user"`
	Assistant string `json:"assistant"`
}

type Timeouts struct {
	RequestSeconds  int `json:"request_seconds"`
	ShutdownSeconds int `json:"shutdown_seconds"`
}

type AGUI struct {
	ChunkSize    int        `json:"chunk_size"`
	DefaultRunID string     `json:"default_run_id"`
	Events       AGUIEvents `json:"events"`
}

type AGUIEvents struct {
	RunStarted         string `json:"run_started"`
	TextMessageStart   string `json:"text_message_start"`
	TextMessageContent string `json:"text_message_content"`
	TextMessageEnd     string `json:"text_message_end"`
	RunFinished        string `json:"run_finished"`
	RunError           string `json:"run_error"`
}

// Load carrega os padrões embutidos e aplica as variáveis de ambiente.
func Load() (Config, error) {
	var cfg Config
	if err := json.Unmarshal(defaultsJSON, &cfg); err != nil {
		return cfg, err
	}
	applyEnv(&cfg)
	return cfg, nil
}

func applyEnv(cfg *Config) {
	cfg.Listen = envString("LISTEN", cfg.Listen)
	cfg.DataDir = envString("DATA_DIR", cfg.DataDir)
	cfg.PluginDir = envString("PLUGIN_DIR", cfg.PluginDir)
	cfg.GatewayURL = envString("GATEWAY_URL", cfg.GatewayURL)
	cfg.NodeID = envString("NODE_ID", cfg.NodeID)
	cfg.Token = envString("TOKEN", cfg.Token)
	cfg.MaxSteps = envInt("MAX_STEPS", cfg.MaxSteps)
	cfg.PollMS = envInt("POLL_MS", cfg.PollMS)
	cfg.EdgeAllowlist = envList("EDGE_ALLOWLIST", cfg.EdgeAllowlist)
	cfg.Model.BaseURL = envString("MODEL_BASE_URL", cfg.Model.BaseURL)
	cfg.Model.APIKey = envString("MODEL_API_KEY", cfg.Model.APIKey)
	cfg.Model.Name = envString("MODEL_NAME", cfg.Model.Name)
}

func envString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envList(key string, fallback []string) []string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	if len(result) == 0 {
		return fallback
	}
	return result
}
