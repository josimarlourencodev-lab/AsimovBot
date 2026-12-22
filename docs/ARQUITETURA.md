# Arquitetura

## Visão geral

O `asimovbot` é escrito **somente em Python**, usando apenas a biblioteca padrão:

- `asimovbot/gateway.py` — servidor HTTP WSGI e ponto de entrada;
- `asimovbot/edge.py` — agente leve para Pi/VPS;
- `asimovbot/plugin_echo.py` — plugin de exemplo;
- `asimovbot/core/` — memória, skills e loop com o modelo;
- `asimovbot/plugins/` — supervisor de plugins;
- `asimovbot/config.py` e `asimovbot/defaults.json` — defaults compartilhados.

## Decisões

1. **Somente Python, sem dependências externas.** `http.server`, `urllib.request`, `json`, `subprocess`, `threading` e `unittest` cobrem tudo. Isso facilita rodar na Pi Zero 2 W e em containers mínimos.
2. **Um único lugar para defaults.** `asimovbot/defaults.json` é lido por `config.load()`. Nenhum módulo repete portas, rotas, métodos ou limites.
3. **Compatibilidade OpenClaw no controle, não no runtime.** O clone usa plugins ESM carregados `in-process` e registrados via `register(api)`; não existe protocolo nativo de plugin por stdio. Aqui o `openclaw.plugin.json` é lido como *control plane* (identidade, `configSchema`, `contracts.tools`, `toolMetadata`, `activation`) e o `hybrid.plugin.json` diz como executar o adaptador Python ou MCP como processo filho.
4. **MCP mantém o transporte por stdio.** É o mesmo modelo do clone: `initialize`, notificação `notifications/initialized`, `tools/list` e `tools/call`.
5. **AG-UI para o OpenBot.** O endpoint `/agui` emite eventos SSE com o resultado de `agent.run`. O clone não contém AG-UI/CopilotKit/OpenBot; essa integração é própria deste projeto.
6. **Edge por HTTP.** O agente edge registra-se, consulta tarefas e devolve resultados. O mesmo gateway serve local ou na nuvem.

## Compatibilidade com o manifesto OpenClaw

`asimovbot/plugins/manifest.py` lê os campos que realmente importam:

- `id` e `configSchema` são obrigatórios;
- ids reservados pelo core são rejeitados (`plugin.reserved_ids`);
- `contracts.tools` define propriedade das tools; a lista do runtime precisa bater exatamente com ela;
- `toolMetadata` preserva `optional`, `sideEffecting`, `replaySafe`, `loading`, `workspaceAccess` e `policyOperations`;
- `activation.onStartup` decide se o plugin sobe no startup; o omitido não sobe, a menos que o `hybrid.plugin.json` diga `onStartup: true`;
- o schema de entrada é publicado como `parameters`, nome usado pelo SDK do OpenClaw. MCP continua usando `inputSchema`, e `protocol.schema()` normaliza os dois.

Antes de expor uma tool, `asimovbot/plugins/policy.py` aplica `deny`, `allow`, `optional_allow` e a declaração do manifesto. `Manager` mantém registros separados de plugins e de tools, com `owner(nome)` para rastrear propriedade.

## Namespace MCP

Tools MCP recebem `<servidor>__<tool>`, com caracteres inválidos substituídos, prefixo limitado a 30 caracteres e nome completo a 64. Colisões ganham sufixo numérico. Os limites e o separador vêm de `mcp` em `defaults.json`.

## Fluxo de uma execução

1. Cliente chama `POST /api/v1/run` ou `POST /agui`.
2. `httpapi` valida a requisição e chama `core.Engine.run`.
3. O núcleo faz `Memory.recall` e lê o contexto de `Skills`.
4. O núcleo pede a lista de ferramentas ao supervisor de plugins.
5. O modelo é chamado. Se pedir tools, o núcleo executa cada uma e devolve o resultado ao modelo.
6. O texto final é salvo na memória.
7. A sequência de tools usadas é registrada; ao repetir `repeat_threshold` vezes, vira uma skill.

## Concorrência

`Engine` usa um `threading.Lock` em `run`. Isso serializa execuções e mantém memória e skills consistentes sem lógica complexa de concorrência. O servidor WSGI é multithread para aceitar requisições concurrentes.

## Persistência

| Arquivo | Conteúdo |
|---|---|
| `data/memory.jsonl` | Uma lembrança por linha |
| `data/skills.json` | Skills aprendidas, com contador de uso |

Os nomes dos arquivos vêm de `data_files` em `defaults.json`.

## Limitações conhecidas

- O clone aceita JSON5 em `openclaw.plugin.json`; o compat layer Python usa `json` e exige JSON válido.
- Plugins nativos do OpenClaw (ESM/TypeScript) não são executados aqui: são substituídos por adaptadores Python ou por MCP stdio.
- Não há hooks, providers, canais nem `register(api)` neste MVP; apenas registro de tools.

## Fora do MVP

Atropos RL, treino de modelo, sandbox gVisor, UI do OpenBot e autenticação enterprise.
