# MEMORY.md

Memória persistente do projeto para agentes. Atualize quando uma decisão mudar.

## Estado atual

- Repositório publicado em `https://github.com/josimarlourencodev-lab/AsimovBot.git`, branch `main`.
- Migração completa de Go para Python concluída em commits pequenos e incrementais.
- Testes com `unittest` (19 casos) e smoke test HTTP passaram.

## Decisões registradas

- O projeto chama-se **asimovbot**; pacote Python `asimovbot`, documentação em português.
- **Somente Python**, usando apenas a biblioteca padrão — sem dependências externas obrigatórias. Go, Rust e C++ foram removidos.
- Defaults centralizados em `asimovbot/defaults.json` e carregados por `asimovbot/config.py`. Variáveis de ambiente sobrescrevem apenas os campos listados em `docs/FUNCIONAMENTO.md`.
- Helpers compartilhados: `asimovbot/collections.py`, `asimovbot/protocol.py`, `asimovbot/rpcline.py`.
- API HTTP implementada como aplicação WSGI (`asimovbot/httpapi/server.py`), servida por `wsgiref.simple_server`.
- Estudo do clone OpenClaw: plugins nativos são ESM `in-process` via `register(api)`; não há protocolo de plugin por stdio. Por isso, `openclaw.plugin.json` é control plane e `hybrid.plugin.json` descreve o adaptador Python/MCP.
- Adaptadores Python são iniciados com o interpretador atual (`sys.executable`) e `PYTHONPATH` apontando para a raiz do projeto; `command` vazio no manifesto significa esse modo.
- Compatibilidade obrigatória: **OpenClaw + MCP + AG-UI**. Hermes contribui só com memória, skills e aprendizado por repetição; **sem Atropos RL**.
- JSON Schema de ferramentas é publicado como `parameters` (OpenClaw). MCP continua com `inputSchema`; `protocol.schema()` normaliza.
- Namespace MCP: `<servidor>__<tool>`, com sanitização, limites de 30/64 caracteres e sufixo numérico em colisões.
- Tools são validadas em duas vias: `contracts.tools` × ferramentas do runtime, mais policy `deny`/`allow`/`optional_allow`.
- O gateway roda local, em VPS, ou com edge na Pi Zero 2 W via HTTP. O edge usa allowlist para `local.exec`.

## Limitações conhecidas

- JSON5 do OpenClaw não é aceito — o compat layer usa `json` padrão do Python.
- Plugins ESM/TypeScript do OpenClaw não são executados; use adaptador Python ou MCP stdio.
- Hooks, providers, canais e `register(api)` ficaram fora do MVP.
- `Engine.run` usa mutex: execuções são serializadas.

## Preferências do usuário

- Código com leitura fácil: funções curtas, nomes claros, lógica explícita.
- Nada de hardcode espalhado; reutilização de helpers.
- **PRs e commits pequenos**, quebrados por etapa funcional.
- Convenções de Git: Conventional Commits; branch `main`.
- O clone em `C:\Users\user\Documents\openclaw` é somente leitura.

## Lições operacionais

- Em Windows, mover a pasta antiga falhou por handle travado. Se isso recorrer, copie arquivo a arquivo e valide antes de continuar.
- O supervisor de plugins precisa usar `Path.rglob`: os manifestos ficam em subpastas (`plugins/examples/echo`).
- `configSchema: {}` é válido no OpenClaw; em Python não teste o dict com `if not`, use `is None`.
- Configure `PYTHONDONTWRITEBYTECODE=1` ao rodar testes para não gerar `__pycache__`, e mantenha `__pycache__/` no `.gitignore`.
