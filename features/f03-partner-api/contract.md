# Feature Contract: F03 - Partner API

## Pré-requisitos
- Ambiente ativo via `bin/up`.
- Chave de parceiro `catraca_partner_secret_key` carregada na seed.

## Itens Verificáveis

| Item | Descrição | Comando / Procedimento | Efeito Observável | Critério PRD |
| :--- | :--- | :--- | :--- | :--- |
| **F03-IT01** | Sem chave ou chave errada responde 401 | Requisição a qualquer endpoint sem `X-Api-Key` ou com chave errada | HTTP 401 `{"error":"unauthorized"}` | R02, R13 |
| **F03-IT02** | Listagem de eventos em conformidade contratual | `GET /api/partner/events` com chave válida | HTTP 200 com array de eventos, `startsAt` e `availableSeats` | R02, R05 |
| **F03-IT03** | Validação sequencial de erro no POST de compra | Requisição com cartão inválido (422), evento inválido (404), sem vagas (409) | Códigos e payloads de erro estritamente respeitados | R07 |
| **F03-IT04** | Compra aceita com sucesso responde 202 | POST de compra com dados válidos e vaga disponível | HTTP 202 com `ticketId`, `code` e status `pending` | R06, R08 |
| **F03-IT05** | Consulta de ingresso retorna dados completos | `GET /api/partner/tickets/{ticketId}` | HTTP 200 com `ticketId`, `code`, `eventId`, `status`, `checkedIn` | R09 |
| **F03-IT06** | Critério Cross-Feature F03 -> F04 | Compra via API é integrada de forma transparente ao motor assíncrono F04 | Status é atualizado em background respeitando delay do cartão | Cross-Feature F03/F04 |
