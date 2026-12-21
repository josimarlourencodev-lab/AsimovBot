package core

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"

	"asimovbot/internal/config"
	"asimovbot/internal/protocol"
)

// ToolRunner é a ponte entre o núcleo e o supervisor de plugins.
type ToolRunner interface {
	Tools() []protocol.ToolDescriptor
	Call(name string, arguments json.RawMessage) (protocol.ToolResult, error)
}

// Engine executa recall -> modelo -> tools -> remember.
type Engine struct {
	mu        sync.Mutex
	cfg       config.Config
	memory    *Memory
	skillBook *Skills
	model     *Model
	runner    ToolRunner
}

type RunRequest struct {
	SessionID string `json:"session_id"`
	Input     string `json:"input"`
	MaxSteps  int    `json:"max_steps"`
}

type RunResponse struct {
	SessionID string   `json:"session_id"`
	Output    string   `json:"output"`
	Steps     int      `json:"steps"`
	Tools     []string `json:"tools"`
	Skill     string   `json:"skill"`
}

func New(cfg config.Config, runner ToolRunner) *Engine {
	return &Engine{
		cfg:       cfg,
		memory:    LoadMemory(filepath.Join(cfg.DataDir, cfg.DataFiles.Memory)),
		skillBook: LoadSkills(filepath.Join(cfg.DataDir, cfg.DataFiles.Skills), cfg),
		model:     NewModel(cfg),
		runner:    runner,
	}
}

func (e *Engine) Run(ctx context.Context, request RunRequest) (RunResponse, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	session := request.SessionID
	if session == "" {
		session = e.cfg.SessionDefault
	}
	maxSteps := request.MaxSteps
	if maxSteps <= 0 {
		maxSteps = e.cfg.MaxSteps
	}

	messages := []chatMessage{
		{Role: e.cfg.Roles.Assistant, Content: e.systemPrompt(request.Input)},
		{Role: e.cfg.Roles.User, Content: request.Input},
	}
	used := make([]string, 0)
	answer := ""

	for step := 0; step < maxSteps; step++ {
		message, err := e.model.Chat(ctx, messages, toModelTools(e.runner.Tools()))
		if err != nil {
			return RunResponse{}, err
		}
		if len(message.ToolCalls) == 0 {
			answer = message.Content
			break
		}

		messages = append(messages, message)
		for _, call := range message.ToolCalls {
			used = append(used, call.Function.Name)
			result, err := e.runner.Call(call.Function.Name, call.Function.Arguments)
			if err != nil {
				result = protocol.ErrorResult(err.Error())
			}
			messages = append(messages, chatMessage{
				Role:       "tool",
				ToolCallID: call.ID,
				Content:    toolResultJSON(result),
			})
		}
	}

	e.memory.Remember(e.cfg.Roles.User, request.Input, session)
	e.memory.Remember(e.cfg.Roles.Assistant, answer, session)
	skill := e.skillBook.Record(used)
	return RunResponse{
		SessionID: session,
		Output:    answer,
		Steps:     len(used),
		Tools:     used,
		Skill:     skill,
	}, nil
}

func (e *Engine) systemPrompt(input string) string {
	var out strings.Builder
	out.WriteString(e.cfg.Prompt.System)
	out.WriteString("\n\n")
	out.WriteString(e.cfg.Prompt.MemoryPrefix)
	for _, item := range e.memory.Recall(input, e.cfg.Learning.MemoryLimit) {
		out.WriteString(item.Text)
		out.WriteString("\n")
	}
	out.WriteString("\n")
	out.WriteString(e.skillBook.Context())
	return out.String()
}

func (e *Engine) Remember(role, text, session string) {
	e.memory.Remember(role, text, session)
}

func (e *Engine) Recall(query string, limit int) []MemoryItem {
	return e.memory.Recall(query, limit)
}

func (e *Engine) Skills() []Skill {
	return e.skillBook.All()
}

func (e *Engine) CreateSkill(name string, steps []string) Skill {
	return e.skillBook.Create(name, steps)
}

func (e *Engine) ApplySkill(name string) ([]string, bool) {
	return e.skillBook.Apply(name)
}
