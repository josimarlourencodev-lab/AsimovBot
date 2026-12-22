# AGENTS.md

Instruções para agentes de código que trabalham neste repositório.

## Identidade do projeto

- Nome: **asimovbot**.
- Linguagem: **Python puro**, sem dependências externas (somente biblioteca padrão).
- Pacote: `asimovbot` — use sempre `from asimovbot...` nos imports.
- Idioma da documentação e das mensagens: **português**.
- Repositório: `https://github.com/josimarlourencodev-lab/AsimovBot.git`, branch `main`.

## Regras obrigatórias

1. **Somente Python.** Não adicione Go, Rust, C++, Node ou outras linguagens ao núcleo. Plugins externos via MCP podem estar em outra linguagem, mas o adaptador deste repo é Python.
2. **Nada de valores espalhados.** Portas, rotas, métodos JSON-RPC, limites, timeouts, prompts, policy e namespace MCP ficam em `asimovbot/defaults.json`, carregado por `asimovbot/config.py`. Se precisar de um valor novo, adicione ao JSON e leia pelo `cfg`.
3. **Reutilize código.** Use `asimovbot/collections.py`, `asimovbot/protocol.py` e `asimovbot/rpcline.py` em vez de recriar lógica equivalente.
4. **Código fácil de ler.** Funções curtas, nomes claros e lógica explícita. Prefira vários arquivos pequenos a um arquivo grande.
5. **Clone do OpenClaw é somente leitura.** `C:\Users\user\Documents\openclaw` serve para estudo; nunca modifique nem execute comandos de Git lá.
6. **Compatibilidade é control plane.** Leia `openclaw.plugin.json` como manifesto (`id`, `configSchema`, `contracts.tools`, `toolMetadata`, `activation`) e `hybrid.plugin.json` como descritor de execução. Não tente executar plugins ESM/TypeScript do OpenClaw neste MVP.
7. **Hermes sem RL.** Use apenas memória persistente, skills e aprendizado por repetição. Não introduza Atropos RL nem treinamento de modelo.
8. **AG-UI é a ponte com CopilotKit/OpenBot.** Não existe AG-UI no clone do OpenClaw; essa camada é própria daqui.

## Estrutura

| Pasta / arquivo | Papel |
|---|---|
| `asimovbot/gateway.py` | API HTTP (WSGI), AG-UI e supervisor de plugins |
| `asimovbot/edge.py` | Agente leve para Pi Zero 2 W/VPS |
| `asimovbot/plugin_echo.py` | Plugin Python de exemplo |
| `asimovbot/core/` | Memória, skills, modelo e loop `recall → modelo → tools → remember` |
| `asimovbot/plugins/` | Carregamento de manifestos, policy, namespace MCP e transporte |
| `asimovbot/httpapi/` | Rotas, autenticação e fila de tarefas edge |
| `asimovbot/agui/` | Eventos SSE no formato AG-UI |
| `asimovbot/defaults.json` | Única fonte de defaults |
| `tests/` | Testes com `unittest` |
| `docs/` | Funcionamento, arquitetura e protocolo |

## Antes de terminar uma mudança

```bash
python -m unittest discover -s tests -v
```

Se mexeu em manifestos, valide o JSON e rode o smoke test documentado em `docs/FUNCIONAMENTO.md`.

## Convenções de Git

- Use **Conventional Commits**: `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`.
- Mensagens em português, curtas e no imperativo.
- **Quebre mudanças grandes em commits/PRs pequenos**, cada um com uma etapa funcional e testável.
- Não commite `data/`, `.env`, `__pycache__/`, `*.pyc`, `.venv/` — já estão no `.gitignore`.
- Branch principal: `main`. Remote: `origin`.

## Documentação

- `docs/FUNCIONAMENTO.md` — guia prático e solução de problemas.
- `docs/ARQUITETURA.md` — decisões e limitações de compatibilidade.
- `docs/PROTOCOLO.md` — rotas, JSON-RPC, policy e eventos AG-UI.
- `MEMORY.md` — decisões e contexto persistente para agentes.
