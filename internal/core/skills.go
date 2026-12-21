package core

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"sync"

	"asimovbot/internal/config"
)

type Skill struct {
	Name  string   `json:"name"`
	Steps []string `json:"steps"`
	Uses  int      `json:"uses"`
}

// Skills cria uma skill quando a mesma sequência de tools aparece
// repeat_threshold vezes.
type Skills struct {
	mu       sync.Mutex
	path     string
	cfg      config.Learning
	noSkills string
	header   string
	bullet   string
	Items    []Skill
	history  [][]string
}

func LoadSkills(path string, cfg config.Config) *Skills {
	skills := &Skills{
		path:     path,
		cfg:      cfg.Learning,
		noSkills: cfg.Prompt.NoSkills,
		header:   cfg.Prompt.SkillsHeader,
		bullet:   cfg.Prompt.SkillBullet,
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return skills
	}
	_ = json.Unmarshal(content, &skills.Items)
	return skills
}

func (s *Skills) Record(sequence []string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(sequence) < s.cfg.MinSteps {
		return ""
	}
	s.history = append(s.history, slices.Clone(sequence))

	repetitions := 0
	for _, previous := range s.history {
		if slices.Equal(previous, sequence) {
			repetitions++
		}
	}
	if repetitions < s.cfg.RepeatThreshold {
		return ""
	}

	for i := range s.Items {
		if slices.Equal(s.Items[i].Steps, sequence) {
			s.Items[i].Uses++
			s.save()
			return s.Items[i].Name
		}
	}

	name := s.cfg.AutoPrefix + strings.Join(sequence, s.cfg.NameSeparator)
	if len(name) > s.cfg.NameMaxChars {
		name = name[:s.cfg.NameMaxChars]
	}
	s.Items = append(s.Items, Skill{Name: name, Steps: slices.Clone(sequence), Uses: repetitions})
	s.save()
	return name
}

func (s *Skills) Context() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.Items) == 0 {
		return s.noSkills
	}
	var out strings.Builder
	out.WriteString(s.header)
	limit := s.cfg.ContextLimit
	if limit <= 0 || limit > len(s.Items) {
		limit = len(s.Items)
	}
	for i := 0; i < limit; i++ {
		out.WriteString(s.bullet)
		out.WriteString(s.Items[i].Name)
		out.WriteString(s.cfg.StepSeparator)
		out.WriteString(strings.Join(s.Items[i].Steps, s.cfg.StepSeparator))
		out.WriteString("\n")
	}
	return out.String()
}

func (s *Skills) All() []Skill {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.Items)
}

func (s *Skills) Create(name string, steps []string) Skill {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := Skill{Name: name, Steps: slices.Clone(steps)}
	s.Items = append(s.Items, item)
	s.save()
	return item
}

func (s *Skills) Apply(name string) ([]string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, item := range s.Items {
		if item.Name == name {
			return slices.Clone(item.Steps), true
		}
	}
	return nil, false
}

func (s *Skills) save() {
	encoded, err := json.MarshalIndent(s.Items, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(s.path, encoded, 0o644)
}
