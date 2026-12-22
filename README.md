# asimovbot

Agente híbrido escrito **somente em Python** (biblioteca padrão, sem dependências externas), convergindo três ecossistemas:

- **OpenClaw** — manifesto `openclaw.plugin.json` e `contracts.tools`;
- **Hermes Agent** — memória persistente, skills aprendidas por repetição e loop de autoaprendizado (sem Atropos RL);
- **CopilotKit/OpenBot** — integração via **AG-UI** (SSE), com **MCP** como protocolo adicional de ferramentas.

Roda local, em VPS, ou dividido: gateway na nuvem e agente leve na edge (Pi Zero 2 W) via HTTP.

## Componentes

| Arquivo / pasta | Responsabilidade |
|---|---|
| `asimovbot/gateway.py` | API HTTP (WSGI), AG-UI, adapter OpenClaw/MCP, fila de tarefas edge |
| `asimovbot/edge.py` | Agente leve que registra, faz polling e executa ferramentas locais |
| `asimovbot/plugin_echo.py` | Plugin Python de exemplo com manifesto OpenClaw |
| `asimovbot/core/` | Memória, skills, modelo e loop `recall → modelo → tools → remember` |
| `asimovbot/plugins/` | Carregamento de manifestos, policy, namespace MCP e transporte |
| `asimovbot/defaults.json` | Única fonte de valores padrão |

### Fluxo

```
OpenBot / cliente
        | AG-UI (SSE)
        v
  [Python gateway :8080] ---- [modelo OpenAI-compatible]
        |
        +--> [core Python] --> memória + skills em disco
        |
        +--> [plugins OpenClaw / MCP / Python]
        ^
        | HTTP (local ou nuvem)
  [Python edge agent]  (Pi Zero 2 W / VPS)
```

## Padrões do projeto

- **Sem valores hardcoded espalhados.** Todos os defaults ficam em `asimovbot/defaults.json`.
- **Código fácil de ler.** Funções curtas, nomes claros e lógica explícita.
- **Reutilização.** JSON-RPC, tool results e config são compartilhados entre gateway, plugins e edge.

> **Compatibilidade estudada no clone local:** no OpenClaw, plugins nativos são ESM carregados `in-process` via `register(api)` — não existe protocolo de plugin por stdio. O que este projeto reaproveita é o **manifesto** (`id`, `configSchema`, `contracts.tools`, `toolMetadata`, `activation`) e o modelo MCP. A ponte com adaptadores Python/MCP por JSON-RPC sobre stdio é uma extensão deste projeto, não um contrato OpenClaw. AG-UI/CopilotKit/OpenBot também não existem no clone; são a camada de integração daqui.

O manifesto de exemplo `plugins/examples/echo/openclaw.plugin.json` segue esse formato: `id` e `configSchema` obrigatórios, `contracts.tools` com os nomes implementados e `activation.onStartup`. JSON5 do OpenClaw não é aceito — use JSON válido.

## Começando

```bash
cp .env.example .env
# edite MODEL_BASE_URL / MODEL_API_KEY / MODEL_NAME

export MODEL_API_KEY=...
python -m asimovbot.gateway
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
# copie o projeto e rode na Pi, definindo GATEWAY_URL=https://seu-servidor:8080
python -m asimovbot.edge
```

Testes:

```bash
python -m unittest discover -s tests -v
```

Documentação:
- `AGENTS.md` — regras para agentes que trabalham neste repositório
- `MEMORY.md` — decisões e contexto persistente
- `docs/FUNCIONAMENTO.md` — guia prático, fluxos e solução de problemas
- `docs/ARQUITETURA.md` — decisões e compatibilidade com o OpenClaw
- `docs/PROTOCOLO.md` — rotas HTTP, JSON-RPC, policy e eventos AG-UI
