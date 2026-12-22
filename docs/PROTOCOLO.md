# Protocolo

## HTTP (gateway)

As rotas abaixo vêm de `routes` em `asimovbot/defaults.json`.

| Método | Rota | Uso |
|---|---|---|
| GET | `/healthz` | Health check e contagem de tools |
| POST | `/api/v1/run` | Executa `agent.run` |
| POST | `/api/v1/webhook` | Webhook para n8n/automação (`chatInput`/`sessionId` → `output`) |
| GET | `/api/v1/tools` | Lista ferramentas |
| POST | `/api/v1/tools/call` | Chama uma ferramenta |
| POST | `/api/v1/memory/remember` | Salva lembrança |
| GET | `/api/v1/memory/recall?q=...&limit=5` | Busca lembranças |
| GET | `/api/v1/skills` | Lista skills |
| POST | `/api/v1/skills/create` | Cria skill manualmente |
| POST | `/api/v1/skills/apply` | Aplica uma skill |
| POST | `/agui` | SSE no formato AG-UI |
| POST | `/edge/register` | Registro do agente edge |
| GET | `/edge/tasks?node=...` | Próxima tarefa |
| POST | `/edge/tasks` | Enfileira tarefa |
| POST | `/edge/tasks/{id}/result` | Resultado da tarefa |
| GET | `/api/v1/results/{id}` | Consulta resultado |

Quando `TOKEN` está definido, todas as rotas exigem `Authorization: Bearer <token>`. O esquema vem de `model.auth_scheme`.

### Exemplo de run

```bash
curl -X POST http://localhost:8080/api/v1/run \
  -H 'content-type: application/json' \
  -d '{"session_id":"local","input":"olá"}'
```

Resposta:

```json
{
  "session_id": "local",
  "output": "Olá! Como posso ajudar?",
  "steps": 0,
  "tools": [],
  "skill": ""
}
```

## JSON-RPC sobre stdio (plugins)

Uma linha por mensagem. Os métodos vêm de `methods` em `defaults.json`.

```json
{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"echo","arguments":{"input":"oi"}}}
```

Resposta de `tools/call`:

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "result": {
    "content": [{"type": "text", "text": "oi"}],
    "isError": false
  }
}
```

Para MCP, o supervisor envia `initialize`, depois a notificação `notifications/initialized`, e então usa `tools/list` e `tools/call`. Tools MCP são expostas como `<servidor>__<tool>`.

### Formato do descritor de tool

O descritor publicado em `/api/v1/tools` usa `parameters` para o JSON Schema, como o SDK do OpenClaw. MCP continua enviando `inputSchema`; `protocol.schema()` normaliza os dois.

```json
{
  "name": "echo",
  "description": "Tool echo (OpenClaw)",
  "parameters": {"type": "object"},
  "replaySafe": true,
  "loading": "always"
}
```

Campos adicionais preservados de `toolMetadata`: `optional`, `sideEffecting`, `workspaceAccess` e `policyOperations`.

### Policy

`tool_policy` em `defaults.json` controla a exposição:

- `deny` bloqueia sempre;
- `optional_allow` libera tools marcadas como `optional`;
- `allow`, quando não vazio, funciona como lista branca;
- `default_loading` e `default_replay_safe` definem metadados quando ausentes;
- tools declaradas em `contracts.tools` precisam existir no runtime, e o runtime não pode inventar tools não declaradas.

## Eventos AG-UI

Sequência emitida em `/agui`:

```
RUN_STARTED
TEXT_MESSAGE_START
TEXT_MESSAGE_CONTENT  (repetido)
TEXT_MESSAGE_END
RUN_FINISHED
```

Em caso de erro: `RUN_ERROR` seguido de `RUN_FINISHED`.
