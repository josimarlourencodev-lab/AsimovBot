package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"asimovbot/internal/collections"
	"asimovbot/internal/config"
)

type client struct {
	cfg    config.Config
	client *http.Client
}

type task struct {
	ID          string `json:"id"`
	NodeID      string `json:"node_id"`
	Kind        string `json:"kind"`
	PayloadJSON string `json:"payload_json"`
	Status      string `json:"status"`
}

type result struct {
	NodeID string `json:"node_id"`
	OK     bool   `json:"ok"`
	Output string `json:"output"`
	Error  string `json:"error"`
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	agent := &client{
		cfg:    cfg,
		client: &http.Client{Timeout: time.Duration(cfg.Timeouts.RequestSeconds) * time.Second},
	}

	agent.register()
	for {
		item, found := agent.nextTask()
		if found {
			answer := agent.execute(item)
			agent.report(item.ID, answer)
		}
		time.Sleep(time.Duration(cfg.PollMS) * time.Millisecond)
	}
}

func (c *client) endpoint(route string) string {
	return strings.TrimRight(c.cfg.GatewayURL, "/") + route
}

func (c *client) post(route string, value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	response, err := c.client.Post(c.endpoint(route), "application/json", bytes.NewReader(encoded))
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	return readBody(response)
}

func readBody(response *http.Response) ([]byte, error) {
	var buffer bytes.Buffer
	if _, err := buffer.ReadFrom(response.Body); err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("gateway respondeu %s: %s", response.Status, buffer.String())
	}
	return buffer.Bytes(), nil
}

func (c *client) register() {
	_, err := c.post(c.cfg.Routes.EdgeRegister, map[string]any{"node_id": c.cfg.NodeID})
	if err != nil {
		log.Printf("registro falhou: %v", err)
	}
}

func (c *client) nextTask() (task, bool) {
	path := c.cfg.Routes.EdgeTasks + "?node=" + url.QueryEscape(c.cfg.NodeID)
	response, err := c.client.Get(c.endpoint(path))
	if err != nil {
		log.Printf("consulta de tarefas falhou: %v", err)
		return task{}, false
	}
	defer response.Body.Close()
	body, err := readBody(response)
	if err != nil {
		log.Printf("consulta de tarefas falhou: %v", err)
		return task{}, false
	}
	var payload struct {
		Task *task `json:"task"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		log.Printf("tarefa inválida: %v", err)
		return task{}, false
	}
	if payload.Task == nil {
		return task{}, false
	}
	return *payload.Task, true
}

func (c *client) execute(item task) result {
	answer := result{NodeID: c.cfg.NodeID}
	var payload struct {
		Tool string `json:"tool"`
		Args struct {
			Command string `json:"command"`
		} `json:"args"`
	}
	if err := json.Unmarshal([]byte(item.PayloadJSON), &payload); err != nil {
		answer.Error = err.Error()
		return answer
	}

	switch payload.Tool {
	case c.cfg.Tasks.Reserved.LocalInfo:
		host, _ := os.Hostname()
		answer.OK = true
		answer.Output = fmt.Sprintf("hostname=%s os=%s arch=%s", host, runtime.GOOS, runtime.GOARCH)
	case c.cfg.Tasks.Reserved.LocalExec:
		fields := strings.Fields(payload.Args.Command)
		if len(fields) == 0 || !collections.Contains(c.cfg.EdgeAllowlist, fields[0]) {
			answer.Error = "comando não permitido"
			return answer
		}
		output, err := exec.Command(fields[0], fields[1:]...).CombinedOutput()
		answer.Output = string(output)
		if err != nil {
			answer.Error = err.Error()
			return answer
		}
		answer.OK = true
	default:
		answer.Error = "tool desconhecida: " + payload.Tool
	}
	return answer
}

func (c *client) report(id string, answer result) {
	path := c.cfg.Routes.EdgeTasksPrefix + url.PathEscape(id) + "/" + c.cfg.EdgeResultSuffix
	if _, err := c.post(path, answer); err != nil {
		log.Printf("envio de resultado falhou: %v", err)
	}
}
