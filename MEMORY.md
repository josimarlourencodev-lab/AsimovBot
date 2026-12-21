# MEMORY.md

Memória persistente do projeto para agentes. Atualize quando uma decisão mudar.

## Estado atual

- Repositório publicado em `https://github.com/josimarlourencodev-lab/AsimovBot.git`, branch `main`.
- Commit inicial: `feat: initial asimovbot`.
- Todos os testes, build e vet passaram na publicação.

## Decisões registradas

- O projeto chama-se **asimovbot**; módulo Go `asimovbot`, documentação em português.
- **Somente Go**: Rust e C++ foram removidos; o antigo núcleo Rust virou `internal/core`.
- Defaults centralizados em `internal/config/defaults.json` e embutidos via `//go:embed`. Variáveis de ambiente sobrescrevem apenas os campos listados em `docs/FUNCIONAMENTO.md`.
- Helpers compartilhados: `internal/collections/contains.go`, `internal/protocol/helpers.go`, `internal/rpcline/rpcline.go`.
- Estudo do clone OpenClaw: plugins nativos são ESM `in-process` via `register(api)`; não há protocolo de plugin por stdio. Por isso, `openclaw.plugin.json` é control plane e `hybrid.plugin.json` descreve o adaptador Go/MCP.
- Compatibilidade obrigatória: **OpenClaw + MCP + AG-UI**. Hermes contribui só com memória, skills e aprendizado por repetição; **sem Atropos RL**.
- JSON Schema de ferramentas é publicado como `parameters` (OpenClaw). MCP continua com `inputSchema`; `ToolDescriptor.Schema()` normaliza.
- Namespace MCP: `<servidor>__<tool>`, com sanitização, limites de 30/64 caracteres e sufixo numérico em colisões.
- Tools são validadas em duas vias: `contracts.tools` × ferramentas do runtime, mais policy `deny`/`allow`/`optional_allow`.
- O gateway roda local, em VPS, ou com edge na Pi Zero 2 W via HTTP. O edge usa allowlist para `local.exec`.

## Limitações conhecidas

- JSON5 do OpenClaw não é aceito — o compat layer usa `encoding/json`.
- Plugins ESM/TypeScript do OpenClaw não são executados; use adaptador Go ou MCP stdio.
- Hooks, providers, canais e `register(api)` ficaram fora do MVP.
- `Engine.Run` usa mutex: execuções são serializadas.

## Preferências do usuário

- Código com leitura fácil: funções curtas, nomes claros, lógica explícita.
- Nada de hardcode espalhado; reutilização de helpers.
- Convenções de Git: Conventional Commits; branch `main`.
- O clone em `C:\Users\user\Documents\openclaw` é somente leitura.

## Lição operacional

- Em Windows, mover a pasta antiga falhou por handle travado. Se isso recorrer, copie arquivo a arquivo e valide com `go test ./...` antes de continuar.
- O supervisor de plugins precisa usar `filepath.WalkDir`: os manifestos ficam em subpastas (`plugins/examples/echo`).
