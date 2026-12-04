# Feature Contract: F03 - Partner API

## Pré-requisitos
- Ambiente ativo via `bin/up`.
- Chave de parceiro `catraca_partner_secret_key` carregada pela seed.

## Itens Verificáveis

| Item | Descrição | Comando / Procedimento | Efeito Observável | Critério PRD |
| :--- | :--- | :--- | :--- | :--- |
| **F03-IT01** | Autenticação `X-Api-Key` obrigatória nas 3 rotas | Executar `GET /api/partner/events`, `POST /api/partner/events/{id}/purchases` e `GET /api/partner/tickets/{id}` sem cabeçalho `X-Api-Key` e com chave inválida | Todas as 6 chamadas respondem HTTP `401` com corpo exato `{"error":"unauthorized"}` | `F03-CA01` (R13) |
| **F03-IT02** | Cross-feature F01 → F03: listagem contratual de eventos publicados | Criar evento rascunho em F01 e consultar `GET /api/partner/events`; publicar evento em F01 e consultar novamente | Rascunho ausente; após publicação, HTTP `200` com array contendo `id`, `name`, `startsAt`, `priceCents` e `availableSeats` corretos | `F03-CA02`, `XF-02` (R02, R05) |
| **F03-IT03** | Precedência de erros no `POST /api/partner/events/{eventId}/purchases` | Enviar: (a) `"cardNumber":"123"` -> 422; (b) `eventId` inexistente/rascunho/cancelado com corpo válido -> 404; (c) evento publicado sem vagas -> 409 | Respostas exatas: `422 {"error":"invalid_request"}`, `404 {"error":"event_not_available"}`, `409 {"error":"sold_out"}` | `F03-CA03` (R06, R07) |
| **F03-IT04** | Compra válida pela API retorna `202` imediato | `POST /api/partner/events/{eventId}/purchases` com `buyerEmail` válido e cartão de 16 dígitos em evento com vaga | HTTP `202` com JSON contendo `ticketId`, `code` e `"status":"pending"`, decrementando `availableSeats` imediatamente | `F03-CA03` (R06) |
| **F03-IT05** | Consulta de ingresso via `GET /api/partner/tickets/{ticketId}` | Consultar um `ticketId` válido (API ou vitrine) e um `ticketId` inexistente | Válido: HTTP `200` com `ticketId`, `code`, `eventId`, `status` e `checkedIn`. Inexistente: HTTP `404 {"error":"ticket_not_found"}` | `F03-CA04` (R09) |
| **F03-IT06** | Cross-feature F03 → F04: processamento assíncrono e liberação de vaga via API | Comprar via API com cartão `4000000000000004`, confirmar `availableSeats` reduzido antes de 30s e consultar ingresso/eventos após 45s | Ingresso passa a `"status":"declined"` e `availableSeats` volta a incrementar | `XF-05` (R05, R06, R07, R08) |

## Mapeamento PRD → Contrato
- `F03-CA01` (R13) → `F03-IT01`
- `F03-CA02` (R02, R05) → `F03-IT02`
- `F03-CA03` (R06, R07) → `F03-IT03`, `F03-IT04`
- `F03-CA04` (R09) → `F03-IT05`
- `XF-02` (`DEP-02: F01 -> F03`) → `F03-IT02`
- `XF-05` (`DEP-05: F03 -> F04`) → `F03-IT06`
