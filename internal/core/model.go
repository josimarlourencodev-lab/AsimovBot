package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"asimovbot/internal/config"
)

type chatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []toolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type toolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"function"`
}

type modelTool struct {
	Type     string `json:"type"`
	Function struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Parameters  json.RawMessage `json:"parameters"`
	} `json:"function"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Tools       []modelTool   `json:"tools,omitempty"`
	ToolChoice  string        `json:"tool_choice,omitempty"`
	Temperature float64       `json:"temperature"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

// Model fala com qualquer API compatível com o formato de chat da OpenAI.
type Model struct {
	cfg    config.Model
	client *http.Client
}

func NewModel(cfg config.Config) *Model {
	return &Model{
		cfg:    cfg.Model,
		client: &http.Client{Timeout: time.Duration(cfg.Timeouts.RequestSeconds) * time.Second},
	}
}

func (m *Model) Chat(ctx context.Context, messages []chatMessage, tools []modelTool) (chatMessage, error) {
	body := chatRequest{
		Model:       m.cfg.Name,
		Messages:    messages,
		Tools:       tools,
		ToolChoice:  m.cfg.ToolChoice,
		Temperature: m.cfg.Temperature,
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return chatMessage{}, err
	}

	address := strings.TrimRight(m.cfg.BaseURL, "/") + m.cfg.ChatPath
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(encoded))
	if err != nil {
		return chatMessage{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	if m.cfg.APIKey != "" {
		request.Header.Set("Authorization", m.cfg.AuthScheme+" "+m.cfg.APIKey)
	}

	response, err := m.client.Do(request)
	if err != nil {
		return chatMessage{}, err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return chatMessage{}, fmt.Errorf("modelo respondeu %s", response.Status)
	}
	var decoded chatResponse
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
		return chatMessage{}, err
	}
	if len(decoded.Choices) == 0 {
		return chatMessage{}, fmt.Errorf("modelo não devolveu choices")
	}
	return decoded.Choices[0].Message, nil
}
