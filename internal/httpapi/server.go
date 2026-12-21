package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"asimovbot/internal/agui"
	"asimovbot/internal/config"
	"asimovbot/internal/core"
	"asimovbot/internal/plugins"
)

type Server struct {
	cfg     config.Config
	engine  *core.Engine
	manager *plugins.Manager
	mux     *http.ServeMux
	mu      sync.Mutex
	seq     int
	tasks   map[string]*task
	results map[string]resultRecord
	nodes   map[string]bool
}

type task struct {
	ID          string `json:"id"`
	NodeID      string `json:"node_id"`
	Kind        string `json:"kind"`
	PayloadJSON string `json:"payload_json"`
	Status      string `json:"status"`
}

type resultRecord struct {
	TaskID string `json:"task_id"`
	NodeID string `json:"node_id"`
	OK     bool   `json:"ok"`
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

func New(cfg config.Config, engine *core.Engine, manager *plugins.Manager) *Server {
	server := &Server{
		cfg:     cfg,
		engine:  engine,
		manager: manager,
		mux:     http.NewServeMux(),
		tasks:   make(map[string]*task),
		results: make(map[string]resultRecord),
		nodes:   make(map[string]bool),
	}
	server.routes()
	return server
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.Token != "" {
			expected := s.cfg.Model.AuthScheme + " " + s.cfg.Token
			if r.Header.Get("Authorization") != expected {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		s.mux.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	s.mux.HandleFunc(s.cfg.Routes.Health, s.health)
	s.mux.HandleFunc(s.cfg.Routes.Run, s.run)
	s.mux.HandleFunc(s.cfg.Routes.Tools, s.tools)
	s.mux.HandleFunc(s.cfg.Routes.ToolsCall, s.callTool)
	s.mux.HandleFunc(s.cfg.Routes.MemoryRemember, s.remember)
	s.mux.HandleFunc(s.cfg.Routes.MemoryRecall, s.recall)
	s.mux.HandleFunc(s.cfg.Routes.Skills, s.listSkills)
	s.mux.HandleFunc(s.cfg.Routes.SkillsCreate, s.createSkill)
	s.mux.HandleFunc(s.cfg.Routes.SkillsApply, s.applySkill)
	s.mux.HandleFunc(s.cfg.Routes.AGUI, agui.Handler(aguiRunner{engine: s.engine}, s.cfg))
	s.mux.HandleFunc(s.cfg.Routes.EdgeRegister, s.registerEdge)
	s.mux.HandleFunc(s.cfg.Routes.EdgeTasks, s.edgeTasks)
	s.mux.HandleFunc(s.cfg.Routes.EdgeTasksPrefix, s.edgeTaskResult)
	s.mux.HandleFunc(s.cfg.Routes.ResultPrefix, s.result)
}

type aguiRunner struct {
	engine *core.Engine
}

func (r aguiRunner) Run(ctx context.Context, sessionID, input string) (string, error) {
	output, err := r.engine.Run(ctx, core.RunRequest{SessionID: sessionID, Input: input})
	return output.Output, err
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	respond(w, map[string]any{"ok": true, "tools": len(s.manager.Tools())})
}

func (s *Server) run(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var request core.RunRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		badRequest(w, err)
		return
	}
	output, err := s.engine.Run(r.Context(), request)
	if err != nil {
		internalError(w, err)
		return
	}
	respond(w, output)
}

func (s *Server) tools(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	respond(w, map[string]any{"tools": s.manager.Tools()})
}

func (s *Server) callTool(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var request struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		badRequest(w, err)
		return
	}
	result, err := s.manager.Call(request.Name, request.Arguments)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	respond(w, result)
}

func (s *Server) remember(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var request struct {
		Role    string `json:"role"`
		Text    string `json:"text"`
		Session string `json:"session"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		badRequest(w, err)
		return
	}
	if request.Role == "" {
		request.Role = s.cfg.Roles.User
	}
	if request.Session == "" {
		request.Session = s.cfg.SessionDefault
	}
	s.engine.Remember(request.Role, request.Text, request.Session)
	respond(w, map[string]any{"ok": true})
}

func (s *Server) recall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	limit := 0
	if value := r.URL.Query().Get("limit"); value != "" {
		if _, err := fmt.Sscan(value, &limit); err != nil {
			badRequest(w, err)
			return
		}
	}
	if limit <= 0 {
		limit = s.cfg.Learning.MemoryLimit
	}
	respond(w, map[string]any{"items": s.engine.Recall(r.URL.Query().Get("q"), limit)})
}

func (s *Server) listSkills(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	respond(w, map[string]any{"skills": s.engine.Skills()})
}

func (s *Server) createSkill(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var request struct {
		Name  string   `json:"name"`
		Steps []string `json:"steps"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		badRequest(w, err)
		return
	}
	respond(w, s.engine.CreateSkill(request.Name, request.Steps))
}

func (s *Server) applySkill(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var request struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		badRequest(w, err)
		return
	}
	steps, found := s.engine.ApplySkill(request.Name)
	if !found {
		http.Error(w, "skill não encontrada", http.StatusNotFound)
		return
	}
	respond(w, map[string]any{"name": request.Name, "steps": steps})
}

func (s *Server) registerEdge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var request struct {
		NodeID string `json:"node_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		badRequest(w, err)
		return
	}
	if request.NodeID == "" {
		request.NodeID = s.cfg.NodeID
	}
	s.mu.Lock()
	s.nodes[request.NodeID] = true
	s.mu.Unlock()
	respond(w, map[string]any{"node_id": request.NodeID, "ok": true})
}

func (s *Server) edgeTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.nextTask(w, r)
	case http.MethodPost:
		s.enqueueTask(w, r)
	default:
		methodNotAllowed(w)
	}
}

func (s *Server) enqueueTask(w http.ResponseWriter, r *http.Request) {
	var request struct {
		NodeID      string `json:"node_id"`
		Kind        string `json:"kind"`
		PayloadJSON string `json:"payload_json"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		badRequest(w, err)
		return
	}
	if request.NodeID == "" {
		request.NodeID = s.cfg.NodeID
	}
	if request.Kind == "" {
		request.Kind = s.cfg.Tasks.DefaultKind
	}

	s.mu.Lock()
	s.seq++
	created := &task{
		ID:          fmt.Sprintf(s.cfg.TaskIDPrefix+"%d", s.seq),
		NodeID:      request.NodeID,
		Kind:        request.Kind,
		PayloadJSON: request.PayloadJSON,
		Status:      s.cfg.Tasks.Pending,
	}
	s.tasks[created.ID] = created
	s.mu.Unlock()
	respond(w, created)
}

func (s *Server) nextTask(w http.ResponseWriter, r *http.Request) {
	node := r.URL.Query().Get("node")
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.tasks {
		if item.Status != s.cfg.Tasks.Pending {
			continue
		}
		if node != "" && item.NodeID != node {
			continue
		}
		item.Status = s.cfg.Tasks.Running
		respond(w, item)
		return
	}
	respond(w, map[string]any{"task": nil})
}

func (s *Server) edgeTaskResult(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, s.cfg.Routes.EdgeTasksPrefix), "/"+s.cfg.EdgeResultSuffix)
	var request struct {
		NodeID string `json:"node_id"`
		OK     bool   `json:"ok"`
		Output string `json:"output"`
		Error  string `json:"error"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		badRequest(w, err)
		return
	}

	s.mu.Lock()
	stored := resultRecord{TaskID: id, NodeID: request.NodeID, OK: request.OK, Output: request.Output, Error: request.Error}
	s.results[id] = stored
	if item, found := s.tasks[id]; found {
		if request.OK {
			item.Status = s.cfg.Tasks.Done
		} else {
			item.Status = s.cfg.Tasks.Failed
		}
	}
	s.mu.Unlock()
	respond(w, stored)
}

func (s *Server) result(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, s.cfg.Routes.ResultPrefix)
	s.mu.Lock()
	stored, found := s.results[id]
	s.mu.Unlock()
	if !found {
		http.Error(w, "resultado não encontrado", http.StatusNotFound)
		return
	}
	respond(w, stored)
}

func respond(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	encoded, err := json.Marshal(value)
	if err != nil {
		internalError(w, err)
		return
	}
	_, _ = w.Write(encoded)
}

func badRequest(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusBadRequest)
}

func internalError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func methodNotAllowed(w http.ResponseWriter) {
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}
