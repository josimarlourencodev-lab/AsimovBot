package core

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"asimovbot/internal/collections"
)

type MemoryItem struct {
	Role    string `json:"role"`
	Text    string `json:"text"`
	Session string `json:"session"`
	TS      int64  `json:"ts"`
}

// Memory guarda lembranças em JSONL e recupera por palavras em comum.
type Memory struct {
	mu    sync.Mutex
	path  string
	items []MemoryItem
}

func LoadMemory(path string) *Memory {
	memory := &Memory{path: path}
	file, err := os.Open(path)
	if err != nil {
		return memory
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var item MemoryItem
		if err := json.Unmarshal(scanner.Bytes(), &item); err == nil {
			memory.items = append(memory.items, item)
		}
	}
	return memory
}

func (m *Memory) Remember(role, text, session string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	item := MemoryItem{Role: role, Text: text, Session: session, TS: time.Now().Unix()}
	m.items = append(m.items, item)

	file, err := os.OpenFile(m.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer file.Close()

	encoded, _ := json.Marshal(item)
	_, _ = fmt.Fprintln(file, string(encoded))
}

func (m *Memory) Recall(query string, limit int) []MemoryItem {
	m.mu.Lock()
	defer m.mu.Unlock()

	queryWords := words(query)
	type rankedItem struct {
		item  MemoryItem
		score int
	}

	ranked := make([]rankedItem, 0, len(m.items))
	for _, item := range m.items {
		score := 1
		if len(queryWords) > 0 {
			textWords := words(item.Text)
			score = 0
			for _, word := range queryWords {
				if collections.Contains(textWords, word) {
					score++
				}
			}
		}
		ranked = append(ranked, rankedItem{item: item, score: score})
	}

	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		return ranked[i].item.TS < ranked[j].item.TS
	})

	if limit <= 0 || limit > len(ranked) {
		limit = len(ranked)
	}
	result := make([]MemoryItem, 0, limit)
	for i := 0; i < limit; i++ {
		result = append(result, ranked[i].item)
	}
	return result
}

func words(text string) []string {
	parts := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}
