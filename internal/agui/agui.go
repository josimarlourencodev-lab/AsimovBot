package agui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"asimovbot/internal/config"
)

// Runner executa uma pergunta e devolve apenas o texto final.
type Runner interface {
	Run(ctx context.Context, sessionID, input string) (string, error)
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type incoming struct {
	ThreadID string    `json:"threadId"`
	RunID    string    `json:"runId"`
	Messages []message `json:"messages"`
}

func Handler(runner Runner, cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var request incoming
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		input := lastUserMessage(request.Messages, cfg.Roles.User)
		threadID := request.ThreadID
		if threadID == "" {
			threadID = cfg.SessionDefault
		}
		runID := request.RunID
		if runID == "" {
			runID = cfg.AGUI.DefaultRunID
		}

		stream, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming indisponível", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		events := cfg.AGUI.Events
		writeEvent(w, stream, events.RunStarted, map[string]any{"threadId": threadID, "runId": runID})

		output, err := runner.Run(r.Context(), threadID, input)
		if err != nil {
			writeEvent(w, stream, events.RunError, map[string]any{"message": err.Error()})
			writeEvent(w, stream, events.RunFinished, map[string]any{"threadId": threadID, "runId": runID})
			return
		}

		writeEvent(w, stream, events.TextMessageStart, map[string]any{
			"messageId": runID,
			"role":      cfg.Roles.Assistant,
		})
		for _, part := range chunks(output, cfg.AGUI.ChunkSize) {
			writeEvent(w, stream, events.TextMessageContent, map[string]any{
				"messageId": runID,
				"delta":     part,
			})
		}
		writeEvent(w, stream, events.TextMessageEnd, map[string]any{"messageId": runID})
		writeEvent(w, stream, events.RunFinished, map[string]any{"threadId": threadID, "runId": runID})
	}
}

func lastUserMessage(messages []message, userRole string) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == userRole {
			return messages[i].Content
		}
	}
	return ""
}

func writeEvent(w http.ResponseWriter, stream http.Flusher, event string, data any) {
	encoded, _ := json.Marshal(data)
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, encoded)
	stream.Flush()
}

func chunks(text string, size int) []string {
	runes := []rune(text)
	if len(runes) == 0 || size <= 0 {
		return nil
	}
	parts := make([]string, 0, (len(runes)+size-1)/size)
	for start := 0; start < len(runes); start += size {
		end := start + size
		if end > len(runes) {
			end = len(runes)
		}
		parts = append(parts, string(runes[start:end]))
	}
	return parts
}
