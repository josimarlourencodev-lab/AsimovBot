# Arquitetura

## Visão geral

O `asimovbot` é um único binário Go com funções separadas por pasta:

- `cmd/gateway` — servidor HTTP e ponto de entrada;
- `cmd/edge` — agente leve para Pi/VPS;
- `cmd/plugin-echo` — plugin de exemplo;
- `internal/core` — memória, skills e loop com o modelo;
- `internal/plugins` — supervisor de plugins;
- `internal/config` — defaults compartilhados.

## Decisões

1. **Somente Go.** Não há Rust nem C++. O núcleo que antes seria Rust vive em `internal/core`.
2. **Um único lugar para defaults.** `internal/config/defaults.json` é embutido no binário e carregado por `config.Load()`. Nenhum módulo repete portas, rotas, métodos ou limites.
3. **Compatibilidade OpenClaw no controle, não no runtime.** O clone usa plugins ESM carregados `in-process` e registrados via `register(api)`; não existe protocolo nativo de plugin por stdio. Aqui o `openclaw.plugin.json` é lido como *control plane* (identidade, `configSchema`, `contracts.tools`, `toolMetadata`, `activation`) e o `hybrid.plugin.json` diz como executar o adaptador Go ou MCP como processo filho.
4. **MCP mantém o transporte por stdio.** É o mesmo modelo do clone: `initialize`, notificação `notifications/initialized`, `tools/list` e `tools/call`.
5. **AG-UI para o OpenBot.** O endpoint `/agui` emite eventos SSE com o resultado do `agent.run`. O clone não contém AG-UI/CopilotKit/OpenBot; essa integração é própria deste projeto.
6. **Edge por HTTP.** O agente edge registra-se, consulta tarefas e devolve resultados. O mesmo gateway serve local ou na nuvem.

## Compatibilidade com o manifesto OpenClaw

`internal/plugins/manifest.go` lê os campos que realmente importam:

- `id` e `configSchema` são obrigatórios;
- ids reservados pelo core são rejeitados (`plugin.reserved_ids`);
- `contracts.tools` define propriedade das tools; a lista do runtime precisa bater exatamente com ela;
- `toolMetadata` preserva `optional`, `sideEffecting`, `replaySafe`, `loading`, `workspaceAccess` e `policyOperations`;
- `activation.onStartup` decide se o plugin sobe no startup; o omitido não sobe, a menos que o `hybrid.plugin.json` diga `onStartup: true`;
- o schema de entrada é publicado como `parameters`, nome usado pelo SDK do OpenClaw. MCP continua usando `inputSchema`.

Antes de expor uma tool, `internal/plugins/policy.go` aplica `deny`, `allow`, `optional_allow` e a declaração do manifesto. `Manager` mantém registros separados de plugins e de tools, com `Owner(nome)` para rastrear propriedade.

## Namespace MCP

Tools MCP recebem `<servidor>__<tool>`, com caracteres inválidos substituídos, prefixo limitado a 30 caracteres e nome completo a 64. Colisões ganham sufixo numérico. Os limites e o separador vêm de `mcp` em `defaults.json`.

## Fluxo de uma execução

1. Cliente chama `POST /api/v1/run` ou `POST /agui`.
2. `httpapi` valida a requisição e chama `core.Engine.Run`.
3. O núcleo faz `Recall` na memória e lê o contexto de skills.
4. O núcleo pede a lista de ferramentas ao supervisor de plugins.
5. O modelo é chamado. Se pedir tools, o núcleo executa cada uma e devolve o resultado ao modelo.
6. O texto final é salvo na memória.
7. A sequência de tools usadas é registrada; ao repetir 3 vezes, vira uma skill.

## Concorrência

`Engine` usa um mutex em `Run`. Isso serializa execuções e mantém memória e skills consistentes sem lógica complexa de concorrência. Para cargas maiores, o próximo passo seria uma fila explícita.

## Persistência

| Arquivo | Conteúdo |
|---|---|
| `data/memory.jsonl` | Uma lembrança por linha |
| `data/skills.json` | Skills aprendidas, com contador de uso |

Os nomes dos arquivos vêm de `data_files` em `defaults.json`.

## Limitações conhecidas

- O clone aceita JSON5 em `openclaw.plugin.json`; o compat layer Go usa `encoding/json` e exige JSON válido.
- Plugins nativos do OpenClaw (ESM/TypeScript) não são executados aqui: são substituídos por adaptadores Go ou por MCP stdio.
- Não há hooks, providers, canais nem `register(api)` neste MVP; apenas registro de tools.

## Fora do MVP

Atropos RL, treino de modelo, sandbox gVisor, UI do OpenBot e autenticação enterprise.
