package core

import (
	"path/filepath"
	"testing"

	"asimovbot/internal/config"
)

func TestMemoryPersistsAndRecalls(t *testing.T) {
	path := filepath.Join(t.TempDir(), "memory.jsonl")
	memory := LoadMemory(path)
	memory.Remember("user", "gatos e cachorros", "ana")
	memory.Remember("user", "receita de bolo", "ana")

	reloaded := LoadMemory(path)
	items := reloaded.Recall("gatos", 5)
	if len(items) != 2 {
		t.Fatalf("esperava 2 itens, obtive %d", len(items))
	}
	if items[0].Text != "gatos e cachorros" {
		t.Fatalf("ordem incorreta: %+v", items)
	}
}

func TestSkillsAreCreatedByRepetition(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skills.json")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	skills := LoadSkills(path, cfg)
	sequence := []string{"echo", "echo"}
	var name string
	for i := 0; i < cfg.Learning.RepeatThreshold; i++ {
		name = skills.Record(sequence)
	}
	if name == "" {
		t.Fatal("skill não criada")
	}
	if len(skills.All()) != 1 || skills.All()[0].Name != name {
		t.Fatalf("skill incorreta: %+v", skills.All())
	}
	steps, found := skills.Apply(name)
	if !found || len(steps) != 2 {
		t.Fatalf("apply falhou: %v %v", steps, found)
	}
}

func TestSkillsIgnoreShortSequences(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skills.json")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	skills := LoadSkills(path, cfg)
	if name := skills.Record([]string{"echo"}); name != "" {
		t.Fatalf("sequência curta gerou skill: %s", name)
	}
}
