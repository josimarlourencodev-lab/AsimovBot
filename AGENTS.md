# AGENTS.md

Instruções para agentes de código que trabalham neste repositório.

## Identidade do projeto

- Nome: **asimovbot**.
- Módulo Go: `asimovbot` — use sempre `asimovbot/internal/...` nos imports.
- Idioma da documentação e das mensagens: **português**.
- Repositório: `https://github.com/josimarlourencodev-lab/AsimovBot.git`, branch `main`.

## Regras obrigatórias

1. **Somente Go.** Não adicione Rust, C++, Node ou qualquer outra linguagem ao núcleo. Plugins externos via MCP podem estar em outra linguagem, mas o adaptador deste repo é Go.
2. **Nada de valores espalhados.** Portas, rotas, métodos JSON-RPC, limites, timeouts, prompts, policy e namespace MCP ficam em `internal/config/defaults.json`, embutido no binário. Se precisar de um valor novo, adicione ao JSON e ao struct em `internal/config/config.go`.
3. **Reutilize código.** Use `internal/collections/contains.go`, `internal/protocol/helpers.go` e `internal/rpcline/rpcline.go` em vez de recriar lógica equivalente.
4. **Código fácil de ler.** Funções curtas, nomes claros e lógica explícita. Prefira vários arquivos pequenos a um arquivo grande.
5. **Clone do OpenClaw é somente leitura.** `C:\Users\user\Documents\openclaw` serve para estudo; nunca modifique nem execute comandos de Git lá.
6. **Compatibilidade é control plane.** Leia `openclaw.plugin.json` como manifesto (`id`, `configSchema`, `contracts.tools`, `toolMetadata`, `activation`) e `hybrid.plugin.json` como descritor de execução. Não tente executar plugins ESM/TypeScript do OpenClaw neste MVP.
7. **Hermes sem RL.** Use apenas memória persistente, skills e aprendizado por repetição. Não introduza Atropos RL nem treinamento de modelo.
8. **AG-UI é a ponte com CopilotKit/OpenBot.** Não existe AG-UI no clone do OpenClaw; essa camada é própria daqui.

## Estrutura

| Pasta | Papel |
|---|---|
| `cmd/gateway` | API HTTP, AG-UI e supervisor de plugins |
| `cmd/edge` | Agente leve para Pi Zero 2 W/VPS |
| `cmd/plugin-echo` | Plugin Go de exemplo |
| `internal/core` | Memória, skills, modelo e loop `recall → modelo → tools → remember` |
| `internal/plugins` | Carregamento de manifestos, policy, namespace MCP e transporte |
| `internal/httpapi` | Rotas, autenticação e fila de tarefas edge |
| `internal/agui` | Eventos SSE no formato AG-UI |
| `internal/config/defaults.json` | Única fonte de defaults |
| `docs/` | Funcionamento, arquitetura e protocolo |

## Antes de terminar uma mudança

```bash
go fmt ./...
go test ./...
go build ./...
go vet ./...
```

Se mexeu em manifestos, valide o JSON e rode o smoke test documentado em `docs/FUNCIONAMENTO.md`.

## Convenções de Git

- Use **Conventional Commits**: `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`.
- Mensagens em português, curtas e no imperativo.
- Não commite `bin/`, `data/`, `.env`, `*.exe`, `*.log` — já estão no `.gitignore`.
- Branch principal: `main`. Remote: `origin`.

## Documentação

- `docs/FUNCIONAMENTO.md` — guia prático e solução de problemas.
- `docs/ARQUITETURA.md` — decisões e limitações de compatibilidade.
- `docs/PROTOCOLO.md` — rotas, JSON-RPC, policy e eventos AG-UI.
- `MEMORY.md` — decisões e contexto persistente para agentes.
