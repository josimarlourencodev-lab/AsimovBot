package agui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"asimovbot/internal/config"
)

type fakeRunner struct {
	output string
	err    error
}

func (f fakeRunner) Run(ctx context.Context, sessionID, input string) (string, error) {
	return f.output, f.err
}

func testConfig(t *testing.T) config.Config {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestHandlerEmitsOrderedEvents(t *testing.T) {
	cfg := testConfig(t)
	body := `{"threadId":"ana","runId":"run-1","messages":[{"role":"user","content":"oi"}]}`
	request := httptest.NewRequest(http.MethodPost, cfg.Routes.AGUI, strings.NewReader(body))
	response := httptest.NewRecorder()

	Handler(fakeRunner{output: "resposta longa o suficiente"}, cfg)(response, request)

	result := response.Body.String()
	for _, event := range []string{"RUN_STARTED", "TEXT_MESSAGE_START", "TEXT_MESSAGE_CONTENT", "TEXT_MESSAGE_END", "RUN_FINISHED"} {
		if !strings.Contains(result, "event: "+event) {
			t.Fatalf("evento ausente: %s\n%s", event, result)
		}
	}
	if strings.Index(result, "RUN_STARTED") > strings.Index(result, "RUN_FINISHED") {
		t.Fatal("eventos fora de ordem")
	}
}

func TestHandlerEmitsError(t *testing.T) {
	cfg := testConfig(t)
	request := httptest.NewRequest(http.MethodPost, cfg.Routes.AGUI, strings.NewReader(`{"messages":[]}`))
	response := httptest.NewRecorder()

	Handler(fakeRunner{err: context.Canceled}, cfg)(response, request)

	if !strings.Contains(response.Body.String(), "event: RUN_ERROR") {
		t.Fatal("RUN_ERROR não emitido")
	}
}

func TestChunks(t *testing.T) {
	result := chunks("abcd", 2)
	if len(result) != 2 || result[0] != "ab" || result[1] != "cd" {
		t.Fatalf("chunks incorreto: %v", result)
	}
}
