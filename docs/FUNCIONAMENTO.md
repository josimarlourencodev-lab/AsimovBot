# Funcionamento

Este documento explica **como o sistema roda na prática**. Para detalhes de decisões, veja `ARQUITETURA.md`; para o contrato de rotas e mensagens, veja `PROTOCOLO.md`.

## 1. Visão em um minuto

```
   Cliente (curl, OpenBot, app)
            │
            │ HTTP /api/v1/run  ou  SSE /agui
            ▼
   ┌──────────────────────────────────────┐
   │ gateway (asimovbot/gateway.py)       │
   │  ├─ httpapi: rotas, auth, fila edge  │
   │  ├─ core: memória + skills + modelo  │
   │  └─ plugins: OpenClaw / MCP / Python │
   └──────────────────────────────────────┘
            │                       │
            │ HTTPS                 │ JSON-RPC por stdio
            ▼                       ▼
   ┌────────────────┐      ┌──────────────────────┐
   │ edge (Pi/VPS)  │      │ plugin_echo / MCP    │
   └────────────────┘      └──────────────────────┘
```

Tudo é Python usando somente a biblioteca padrão. O gateway é o centro; o edge é opcional e só aparece quando há tarefas locais para executar.

## 2. Peças e responsabilidades

| Pasta / arquivo | O que faz |
|---|---|
| `asimovbot/gateway.py` | Sobe o servidor WSGI, cria o núcleo, carrega plugins e trata encerramento |
| `asimovbot/edge.py` | Registra o nó, consulta tarefas e devolve resultados |
| `asimovbot/plugin_echo.py` | Plugin de exemplo que responde `tools/list` e `tools/call` |
| `asimovbot/httpapi/server.py` | Rotas, autenticação por token e fila de tarefas edge |
| `asimovbot/core/engine.py` | Loop `recall → modelo → tools → remember` |
| `asimovbot/core/memory.py` | Memória persistente em JSONL |
| `asimovbot/core/skills.py` | Aprendizado por repetição de sequências de tools |
| `asimovbot/core/model.py` | Cliente HTTP para API OpenAI-compatible |
| `asimovbot/plugins/` | Leitura de manifestos, policy, namespace MCP e transporte |
| `asimovbot/agui/agui.py` | Eventos SSE no formato AG-UI |
| `asimovbot/config.py` e `asimovbot/defaults.json` | Única fonte de valores padrão |

## 3. Configuração

Todos os padrões vivem em `asimovbot/defaults.json`, lidos por `config.load()`. A função começa com esses valores e aplica apenas as variáveis abaixo:

| Variável | Sobrescreve | Padrão |
|---|---|---|
| `LISTEN` | `listen` | `:8080` |
| `DATA_DIR` | `data_dir` | `./data` |
| `PLUGIN_DIR` | `plugin_dir` | `./plugins` |
| `GATEWAY_URL` | `gateway_url` | `http://127.0.0.1:8080` |
| `MODEL_BASE_URL` | `model.base_url` | `https://api.openai.com/v1` |
| `MODEL_API_KEY` | `model.api_key` | vazio |
| `MODEL_NAME` | `model.name` | `gpt-4o-mini` |
| `TOKEN` | `token` | vazio |
| `NODE_ID` | `node_id` | `edge-1` |
| `MAX_STEPS` | `max_steps` | `6` |
| `POLL_MS` | `poll_ms` | `1000` |
| `EDGE_ALLOWLIST` | `edge_allowlist` | `uname,hostname,uptime` |

Outros valores — rotas, métodos JSON-RPC, timeouts, limites de aprendizado, prompt, policy e namespace MCP — são alterados no JSON. Isso evita que a mesma constante apareça em dois lugares.

```bash
cp .env.example .env
# edite .env com MODEL_API_KEY e, se quiser, TOKEN
```

> O arquivo `.env` é apenas referência: `config.load()` lê variáveis de ambiente, não o arquivo. Exporte-as ou use `docker compose`, que já carrega `env_file`.

## 4. Como subir

Requisito: **Python 3.11 ou superior**, sem `pip install` obrigatório.

### Local

```bash
export MODEL_API_KEY=sua-chave
python -m asimovbot.gateway
```

O gateway usa `wsgiref.simple_server` na porta definida por `LISTEN` (`:8080` por padrão).

### Docker

```bash
docker compose -f deploy/docker-compose.yml up --build
```

O serviço `edge` está no perfil `edge`:

```bash
docker compose -f deploy/docker-compose.yml --profile edge up
```

### Edge na Pi Zero 2 W

Copie o projeto para a Pi (Python 3.11+), instale apenas a biblioteca padrão e aponte `GATEWAY_URL` para o gateway:

```bash
GATEWAY_URL=https://seu-servidor:8080 python -m asimovbot.edge
```

## 5. Fluxo de uma pergunta

Suponha:

```bash
curl -X POST http://localhost:8080/api/v1/run \
  -H 'content-type: application/json' \
  -d '{"session_id":"ana","input":"olá"}'
```

1. **Autenticação.** Se `TOKEN` estiver definido, `httpapi` exige `Authorization: Bearer <token>` em toda rota.
2. **Normalização.** `session_id` vazio vira `session_default`; `max_steps` zero vira `max_steps` do JSON.
3. **Contexto.** `core.Engine` chama `Skills.context()` e `Memory.recall("olá", memory_limit)`. O texto entra no prompt do sistema usando `prompt.system`, `prompt.memory_prefix` e `prompt.skills_header`.
4. **Ferramentas.** `plugins.Manager.tools()` devolve os descritores já filtrados pela policy. Cada descritor vira `{type:"function", function:{name,description,parameters}}` para o modelo.
5. **Modelo.** `POST {model.base_url}{model.chat_path}` com `model`, `messages`, `tools` e `tool_choice`.
6. **Se o modelo pedir tools:** cada chamada é decodificada, executada via `plugins.Manager.call()`, e o texto do resultado volta em uma mensagem `role=tool` com o mesmo `tool_call_id`. O loop repete até o modelo responder sem tool calls ou atingir `max_steps`.
7. **Persistência.** A pergunta e a resposta final são gravadas em `memory.jsonl` com a sessão informada.
8. **Aprendizado.** A sequência de tools usadas é enviada a `Skills.record()`. Se a mesma sequência aparecer `repeat_threshold` vezes, uma skill `auto_...` é criada em `skills.json`.
9. **Resposta.** O JSON final volta com `session_id`, `output`, `steps`, `tools` e `skill`.

Exemplo de retorno:

```json
{
  "session_id": "ana",
  "output": "Olá! Como posso ajudar?",
  "steps": 0,
  "tools": [],
  "skill": ""
}
```

## 6. Memória, skills e aprendizado

### Memória

`data/memory.jsonl` guarda uma linha por lembrança:

```json
{"role":"user","text":"gatos e cachorros","session":"ana","ts":1797774564}
```

`Memory.recall()` transforma a consulta e o texto em palavras normalizadas (sem acentos, sem pontuação), pontua cada item pelas palavras em comum, ordena do maior para o menor e devolve no máximo `memory_limit` itens. Se a consulta não tiver palavras utilizáveis, todos os itens recebem pontuação 1 e os mais antigos aparecem primeiro.

Rotas: `POST /api/v1/memory/remember` e `GET /api/v1/memory/recall?q=...&limit=5`.

### Skills

Uma skill é um nome mais uma sequência de tools:

```json
{"name":"auto_echo_echo","steps":["echo","echo"],"uses":3}
```

- `min_steps`: sequências menores são ignoradas.
- `repeat_threshold`: número de repetições iguais para criar a skill.
- `auto_prefix`: prefixo do nome gerado automaticamente.
- `name_separator`: separador entre os passos no nome.
- `name_max_chars`: limite do nome.
- `context_limit`: quantas skills entram no prompt.
- `step_separator`: separador usado ao descrever os passos no prompt.

Também é possível criar uma skill na mão com `POST /api/v1/skills/create` e consultar os passos gravados com `POST /api/v1/skills/apply`.

> O aprendizado é por repetição observada, não treinamento de modelo. Não há Atropos RL.

## 7. Ferramentas e plugins

### Como um plugin é descoberto

1. O gateway percorre `plugin_dir` com `Path.rglob()` procurando `hybrid.plugin.json`.
2. `manifest.apply_defaults()` preenche `id`, `kind` e o nome do manifesto OpenClaw quando faltam.
3. Se `openclaw.plugin.json` existir, ele é lido como **control plane**: `id` e `configSchema` obrigatórios, ids em `plugin.reserved_ids` rejeitados.
4. `activation.onStartup` decide se o plugin sobe agora. Se o manifesto não tiver `activation`, o `hybrid.plugin.json` pode liberar com `"activation":{"onStartup":true}`.
5. `plugins/path.resolve_command()` resolve o comando: com `command` vazio usa `sys.executable` (o interpretador atual); caminhos relativos são procurados na pasta do plugin e no `PATH`.
6. O adaptador é iniciado como processo filho com `PYTHONPATH` apontando para a raiz do projeto. O gateway conversa por JSON-RPC 2.0, uma linha por mensagem, em stdin/stdout.

### Wrapper de exemplo

`plugins/examples/echo/hybrid.plugin.json`:

```json
{
  "id": "echo-tool",
  "kind": "python",
  "manifest": "openclaw.plugin.json",
  "command": "",
  "args": ["-m", "asimovbot.plugin_echo"]
}
```

Com `command: ""`, o gateway executa `python -m asimovbot.plugin_echo`. O manifesto OpenClaw declara `"contracts":{"tools":["echo"]}`. Na carga, o gateway compara essa lista com o que o plugin responde em `tools/list`: as duas precisam bater exatamente.

### Metadata e policy

`toolMetadata` é preservado no descritor publicado:

```json
{
  "echo": {"replaySafe": true, "loading": "always"}
}
```

Antes de expor uma tool, `tool_policy` aplica:

1. `deny` — bloqueia sempre;
2. `optional_allow` — libera tools marcadas como `optional`;
3. `allow` — se não vazio, funciona como lista branca;
4. `contracts.tools` — só passa o que foi declarado.

O descritor usa `parameters` para o JSON Schema, como o SDK do OpenClaw. MCP continua enviando `inputSchema`; `protocol.schema()` normaliza os dois para o modelo.

### MCP

Para `kind: "mcp"`, a sequência é:

```
initialize → notifications/initialized → tools/list → tools/call
```

As tools recebem o namespace `<servidor>__<tool>`. Caracteres fora de `A-Za-z0-9_-` viram `invalid_replacement`, o prefixo é cortado em `prefix_max_chars` e o nome completo em `name_max_chars`. Colisões recebem sufixo numérico.

## 8. AG-UI / OpenBot

`POST /agui` recebe `threadId`, `runId` e `messages`. O último `role=user` vira `input`; `threadId` vira a sessão. A resposta é um stream SSE:

```
event: RUN_STARTED
event: TEXT_MESSAGE_START
event: TEXT_MESSAGE_CONTENT   (repetido em pedaços de chunk_size)
event: TEXT_MESSAGE_END
event: RUN_FINISHED
```

Se o núcleo falhar, o gateway emite `RUN_ERROR` e depois `RUN_FINISHED`. Esse formato é a ponte com CopilotKit/OpenBot; ele não vem do OpenClaw.

## 9. Edge (Pi Zero 2 W ou VPS)

O agente edge roda um loop simples:

1. `POST /edge/register` com `node_id`.
2. `GET /edge/tasks?node=<node_id>` para pegar a próxima tarefa `pending`.
3. Executa a ferramenta do campo `payload_json`:
   - `local.info` devolve hostname, OS e arquitetura;
   - `local.exec` executa o comando em `args.command`, desde que o primeiro token esteja em `edge_allowlist`.
4. `POST /edge/tasks/{id}/result` com `ok`, `output` e `error`.
5. Dorme `poll_ms` milissegundos e recomeça.

Exemplo de tarefa:

```bash
curl -X POST http://localhost:8080/edge/tasks \
  -H 'content-type: application/json' \
  -d '{"node_id":"edge-1","kind":"exec","payload_json":"{\"tool\":\"local.exec\",\"args\":{\"command\":\"uname -a\"}}"}'
```

O resultado pode ser consultado em `GET /api/v1/results/{id}`.

## 10. Persistência

| Arquivo | Conteúdo | Criado por |
|---|---|---|
| `data/memory.jsonl` | Uma lembrança por linha | `core.Memory.remember` |
| `data/skills.json` | Skills com contador de uso | `core.Skills._save` |

Os nomes vêm de `data_files` em `defaults.json`. O diretório é criado no `gateway.py` antes de subir o servidor e também ao salvar arquivos.

## 11. Verificação

```bash
bash scripts/check.sh
```

Ou diretamente:

```bash
python -m unittest discover -s tests -v
```

Smoke test rápido, sem modelo configurado:

```bash
python -m asimovbot.gateway &
curl http://localhost:8080/healthz
curl http://localhost:8080/api/v1/tools
curl -X POST http://localhost:8080/api/v1/tools/call \
  -H 'content-type: application/json' \
  -d '{"name":"echo","arguments":{"input":"oi"}}'
```

## 12. Solução de problemas

| Sintoma | Causa provável | Ação |
|---|---|---|
| `plugin encerrou durante tools/list` | `command` ou `args` incorretos no `hybrid.plugin.json` | Confira se `python -m <modulo>` funciona no mesmo ambiente |
| `arquivo não encontrado` ao iniciar o plugin | Caminho relativo fora da pasta do plugin | Use `command: ""` com `args: ["-m", "asimovbot.plugin_echo"]` ou informe o caminho completo |
| Plugin não sobe | `activation.onStartup` ausente/falso | Adicione `"activation":{"onStartup":true}` no manifesto |
| Tool não aparece em `/api/v1/tools` | Policy bloqueando ou nome não declarado | Ajuste `tool_policy` ou `contracts.tools` |
| `tool declarada sem implementação` | `contracts.tools` e `tools/list` divergem | Alinhe os dois lados |
| `tool não declarada no manifesto` | Plugin respondeu uma tool extra | Declare-a ou remova do runtime |
| Modelo falha com HTTP 401 | `MODEL_API_KEY` vazio/inválido | Configure a chave e confira `auth_scheme` |
| Resposta 401 em todas as rotas | `TOKEN` definido sem header | Envie `Authorization: Bearer <token>` |
| Edge não recebe tarefas | `GATEWAY_URL` errado ou `node_id` diferente | Confira as variáveis e `GET /edge/tasks?node=...` |
| Manifesto OpenClaw com comentários falha | O compat layer lê JSON, não JSON5 | Converta para JSON válido |

## 13. Limitações

- JSON5 do OpenClaw não é aceito; use JSON válido.
- Plugins ESM/TypeScript do OpenClaw não são executados: use adaptador Python ou MCP stdio.
- Hooks, providers, canais e `register(api)` não estão neste MVP.
- `Engine.run` usa um mutex: execuções são serializadas para manter memória e skills consistentes.
