# asimovbot

Agente híbrido escrito **somente em Go**, convergindo três ecossistemas:

- **OpenClaw** — manifesto `openclaw.plugin.json` e `contracts.tools`;
- **Hermes Agent** — memória persistente, skills aprendidas por repetição e loop de autoaprendizado (sem Atropos RL);
- **CopilotKit/OpenBot** — integração via **AG-UI** (SSE), com **MCP** como protocolo adicional de ferramentas.

Roda local, em VPS, ou dividido: gateway na nuvem e agente leve na edge (Pi Zero 2 W) via HTTP.

## Componentes

| Pasta | Responsabilidade |
|---|---|
| `cmd/gateway` | API HTTP, AG-UI, adapter OpenClaw/MCP, fila de tarefas edge |
| `cmd/edge` | Agente leve que registra, faz polling e executa ferramentas locais |
| `cmd/plugin-echo` | Plugin Go de exemplo com manifesto OpenClaw |
| `internal/core` | Memória, skills, modelo e loop `recall → modelo → tools → remember` |
| `internal/plugins` | Supervisor de plugins por JSON-RPC sobre stdio |
| `internal/config/defaults.json` | Única fonte de valores padrão |

### Fluxo

```
OpenBot / cliente
        | AG-UI (SSE)
        v
  [Go gateway :8080] ---- [modelo OpenAI-compatible]
        |
        +--> [core Go] --> memória + skills em disco
        |
        +--> [plugins OpenClaw / MCP / Go]
        ^
        | HTTP (local ou nuvem)
  [Go edge agent]  (Pi Zero 2 W / VPS)
```

## Padrões do projeto

- **Sem valores hardcoded espalhados.** Todos os defaults ficam em `internal/config/defaults.json`.
- **Código fácil de ler.** Funções curtas, nomes claros e lógica explícita.
- **Reutilização.** JSON-RPC, tool results e config são compartilhados entre gateway, plugins e edge.

> **Compatibilidade estudada no clone local:** no OpenClaw, plugins nativos são ESM carregados `in-process` via `register(api)` — não existe protocolo de plugin por stdio. O que este projeto reaproveita é o **manifesto** (`id`, `configSchema`, `contracts.tools`, `toolMetadata`, `activation`) e o modelo MCP. A ponte com adaptadores Go/MCP por JSON-RPC sobre stdio é uma extensão deste projeto, não um contrato OpenClaw. AG-UI/CopilotKit/OpenBot também não existem no clone; são a camada de integração daqui.

O manifesto de exemplo `plugins/examples/echo/openclaw.plugin.json` segue esse formato: `id` e `configSchema` obrigatórios, `contracts.tools` com os nomes implementados e `activation.onStartup`. JSON5 do OpenClaw não é aceito — use JSON válido.

## Começando

```bash
cp .env.example .env
# edite MODEL_BASE_URL / MODEL_API_KEY / MODEL_NAME

bash scripts/build.sh
export MODEL_API_KEY=...
./bin/gateway
```

Teste:

```bash
curl http://localhost:8080/healthz
curl -X POST http://localhost:8080/api/v1/run \
  -H 'content-type: application/json' \
  -d '{"session_id":"local","input":"olá"}'
```

Docker:

```bash
docker compose -f deploy/docker-compose.yml up --build
```

Edge na Pi Zero 2 W:

```bash
GOOS=linux GOARCH=arm64 go build -o edge-arm64 ./cmd/edge
# copiar para a Pi e definir GATEWAY_URL=https://seu-servidor:8080
```

Documentação:
- `AGENTS.md` — regras para agentes que trabalham neste repositório
- `MEMORY.md` — decisões e contexto persistente
- `docs/FUNCIONAMENTO.md` — guia prático, fluxos e solução de problemas
- `docs/ARQUITETURA.md` — decisões e compatibilidade com o OpenClaw
- `docs/PROTOCOLO.md` — rotas HTTP, JSON-RPC, policy e eventos AG-UI
