# Integração com n8n

O AsimovBot já é compatível com n8n por **HTTP Request** (o n8n chama o gateway).

## Endpoint recomendado

- `POST /api/v1/webhook`
- Body JSON aceito:
  - `chatInput` (ou `input` / `message`) — texto do usuário
  - `sessionId` (ou `session_id`) — sessão/conversa
- Resposta:

```json
{"output":"...","session_id":"minha-sessao"}
```

Também existe `POST /api/v1/run` (formato nativo): `{"session_id":"...","input":"..."}`.

## Configuração no n8n (HTTP Request)

1. **Method**: `POST`
2. **URL**: `http://SEU_HOST:8080/api/v1/webhook`
3. **Authentication**: se `TOKEN` estiver definido no gateway, use `Generic Credential Type` → Header Auth
   - Name: `Authorization`
   - Value: `Bearer SEU_TOKEN`
4. **Send Body**: ON
5. **Body Content Type**: JSON
6. **JSON/Fields**:
   - `chatInput`: `={{ $json.chatInput }}`
   - `sessionId`: `={{ $json.sessionId || "n8n" }}`

O nó recebe `output` e pode seguir para WhatsApp, Telegram, Slack, banco etc.

## cURL (teste rápido)

```bash
curl -X POST http://localhost:8080/api/v1/webhook \
  -H "content-type: application/json" \
  -d '{"chatInput":"olá","sessionId":"n8n"}'
```

## Notas

- O gateway precisa estar acessível pelo n8n (mesma rede, VPS ou túnel). Se o n8n roda em Docker e o gateway na máquina host, use `http://host.docker.internal:8080`.
- Defina `TOKEN` em produção e envie o header `Authorization`.
- Para chamadas diretas de ferramenta (sem LLM), use `POST /api/v1/tools/call`.
- A fila edge (`/edge/tasks`) também pode ser enfileirada pelo n8n via HTTP Request.
