# Feature Spec: F03 - Partner API

## 1. Visão Geral
API REST estrita com autenticação por chave de API no cabeçalho `X-Api-Key`, serialização JSON fixa e endpoints de listagem de eventos, compra e consulta de ingressos (R02, R05, R06, R07, R08, R09).

## 2. Decisões Técnicas
- **Autenticação**: Middleware checa cabeçalho `X-Api-Key` contra tabela `api_keys`. Se inválida ou ausente, responde HTTP 401 com corpo `{"error":"unauthorized"}`.
- **Precedência de Erros no POST de Compra**:
  1. `422 {"error":"invalid_request"}`: corpo inválido (campos ausentes, e-mail malformado ou cartão != 16 dígitos).
  2. `404 {"error":"event_not_available"}`: evento inexistente, rascunho ou cancelado.
  3. `409 {"error":"sold_out"}`: lotação esgotada.
- **Sucesso de Compra**: HTTP 202 com `ticketId`, `code`, `status: "pending"`.
- **Consulta de Ingresso**: `GET /api/partner/tickets/{ticketId}` respondendo 200 com dados completos ou 404 `ticket_not_found`.
