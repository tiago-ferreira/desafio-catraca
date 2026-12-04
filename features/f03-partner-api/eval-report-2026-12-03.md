# Relatório de Avaliação Independente: F03 - Partner API

- **Data da Avaliação:** 2026-12-03T21:29:00-03:00 (2026-12-04T00:29:00Z)
- **Commit Avaliado:** `6965524` (`6965524c76aa7b5c4e774dfbd2fdf7fba3d6d4d5`)
- **Ferramenta de Avaliação:** Antigravity CLI - Independent Evaluator Subagent
- **Modelo Utilizado:** Gemini (Contexto Isolado)
- **Ambiente de Teste:** Stack Docker Compose ativa (`http://app:8080` na rede `desafio-catraca_default`, correspondente a `http://localhost:8080`) com seed carregada (`org_a@catraca.local` / `X-Api-Key: catraca_partner_secret_key`)
- **Status Geral:** APROVADO

---

## Resumo dos Testes Automatizados (`go test`)

- **Comando:** `go test -v -race ./internal/handler -run TestPartner`
- **Resultado:**
  ```text
  === RUN   TestPartnerAPIWithoutKey
  --- PASS: TestPartnerAPIWithoutKey (0.00s)
  === RUN   TestPartnerAPIWithInvalidKey
  --- PASS: TestPartnerAPIWithInvalidKey (0.00s)
  PASS
  ok  	catraca/internal/handler	1.005s
  ```

---

## Verificação dos Itens Contratuais (`features/f03-partner-api/contract.md`)

Todos os itens abaixo foram verificados com chamadas HTTP reais executadas via cliente Go stdlib (`/tmp/eval_f03.go`) rodando em container `golang:1.27-alpine` conectado à rede `desafio-catraca_default` contra `http://app:8080` (`GET /health` -> `HTTP 200 {"status":"ok"}`).

### Item F03-IT01: Autenticação `X-Api-Key` obrigatória nas 3 rotas (`F03-CA01` / R13)
- **Procedimento:** Enviadas 6 requisições HTTP reais abrangendo as 3 rotas contratuais (`GET /api/partner/events`, `POST /api/partner/events/{id}/purchases`, `GET /api/partner/tickets/{id}`), cada uma sem cabeçalho `X-Api-Key` e com chave inválida (`X-Api-Key: chave_invalida_f03`), além da execução dos testes unitários com `-race`.
- **Evidência:**
  ```text
  [true] GET /api/partner/events (sem header) -> HTTP 401 | body="{\"error\":\"unauthorized\"}"
  [true] GET /api/partner/events (chave inválida) -> HTTP 401 | body="{\"error\":\"unauthorized\"}"
  [true] POST /api/partner/events/{id}/purchases (sem header) -> HTTP 401 | body="{\"error\":\"unauthorized\"}"
  [true] POST /api/partner/events/{id}/purchases (chave inválida) -> HTTP 401 | body="{\"error\":\"unauthorized\"}"
  [true] GET /api/partner/tickets/{id} (sem header) -> HTTP 401 | body="{\"error\":\"unauthorized\"}"
  [true] GET /api/partner/tickets/{id} (chave inválida) -> HTTP 401 | body="{\"error\":\"unauthorized\"}"
  ```
- **Veredito:** APROVADO

### Item F03-IT02: Cross-feature F01 → F03: listagem contratual de eventos publicados (`F03-CA02`, `XF-02` / R02, R05)
- **Procedimento:** Autenticado como Organizador A (`org_a@catraca.local`), criado evento em rascunho `Eval-F03-IT02-1796344087` (`startsAt=2027-06-15T20:00`, `location=Teatro Eval F03`, `capacity=10`, `price=75.50`). Consultado `GET /api/partner/events` antes da publicação; em seguida publicado via `POST /organizer/events/evt_a24c10ad/publish` e consultado `GET /api/partner/events` novamente.
- **Evidência:**
  ```text
  Created draft event: id=evt_a24c10ad, name=Eval-F03-IT02-1796344087, capacity=10, price=75.50
  Before publish: GET /api/partner/events -> HTTP 200, count=1, draft_present=false
  After publish:  GET /api/partner/events -> HTTP 200, count=2, event={"availableSeats":10,"id":"evt_a24c10ad","name":"Eval-F03-IT02-1796344087","priceCents":7550,"startsAt":"2027-06-15T20:00:00+00:00"}
  ```
  O evento em rascunho ficou ausente da listagem; após publicação, apareceu com HTTP `200` contendo exatamente os campos contratuais `id`, `name`, `startsAt`, `priceCents` (`7550`) e `availableSeats` (`10`).
- **Veredito:** APROVADO

### Item F03-IT03: Precedência de erros no `POST /api/partner/events/{eventId}/purchases` (`F03-CA03` / R06, R07)
- **Procedimento:** Criados eventos dedicados para cada estado: rascunho (`Eval-F03-Draft-IT03-1796344087`), publicado e cancelado (`Eval-F03-Cancel-IT03-1796344087`, `evt_ed924988`), e publicado com lotação 1 já ocupada (`Eval-F03-SoldOut-IT03-1796344087`, `evt_b221f966`). Testados todos os cenários de erro e a precedência estrita `422 > 404 > 409`.
- **Evidência:**
  ```text
  Pre-fill soldout event (evt_b221f966): HTTP 202 | {"ticketId":"tkt_8951d012","code":"FQPSR9HL","status":"pending"}
  Cancelled event (evt_ed924988) present in GET /api/partner/events? false
  [true] (a1) cardNumber='123' em evento publicado -> HTTP 422 | body="{\"error\":\"invalid_request\"}"
  [true] (a2) Precedência 422>404: cardNumber='123' em eventId inexistente -> HTTP 422 | body="{\"error\":\"invalid_request\"}"
  [true] (a3) Precedência 422>409: email malformado em evento esgotado -> HTTP 422 | body="{\"error\":\"invalid_request\"}"
  [true] (a4) Campo ausente (sem cardNumber) -> HTTP 422 | body="{\"error\":\"invalid_request\"}"
  [true] (b1) eventId inexistente (UUID) com corpo válido -> HTTP 404 | body="{\"error\":\"event_not_available\"}"
  [true] (b2) eventId inexistente (string não-UUID) com corpo válido -> HTTP 404 | body="{\"error\":\"event_not_available\"}"
  [true] (b3) eventId rascunho com corpo válido -> HTTP 404 | body="{\"error\":\"event_not_available\"}"
  [true] (b4) eventId cancelado com corpo válido -> HTTP 404 | body="{\"error\":\"event_not_available\"}"
  [true] (c1) evento publicado sem vagas (sold_out) -> HTTP 409 | body="{\"error\":\"sold_out\"}"
  ```
- **Veredito:** APROVADO

### Item F03-IT04: Compra válida pela API retorna `202` imediato (`F03-CA03` / R06)
- **Procedimento:** Enviado `POST /api/partner/events/evt_a24c10ad/purchases` com `buyerEmail: "eval_f03_it04_1796344087@catraca.local"` e `cardNumber: "4000000000000001"` no evento publicado com 10 vagas disponíveis, medindo o tempo de resposta e consultando `GET /api/partner/events` imediatamente após.
- **Evidência:**
  ```text
  POST /api/partner/events/evt_a24c10ad/purchases -> HTTP 202 in 0ms | body={"ticketId":"tkt_fc91fdc0","code":"JCCJTBV2","status":"pending"}
  Immediate GET /api/partner/events -> availableSeats=9 (expected 9)
  ```
  A resposta foi imediata (`0ms`, sem aguardar o delay de 2–5s do gateway), retornando HTTP `202` com `ticketId`, `code` e `"status":"pending"`, e decrementando `availableSeats` imediatamente de `10` para `9`.
- **Veredito:** APROVADO

### Item F03-IT05: Consulta de ingresso via `GET /api/partner/tickets/{ticketId}` (`F03-CA04` / R09)
- **Procedimento:** Consultado o ingresso válido `tkt_fc91fdc0` imediatamente após a compra e novamente após 6 segundos (para observar a transição assíncrona do cartão `0001`), além de duas consultas com identificadores inexistentes (UUID e string arbitrária).
- **Evidência:**
  ```text
  Immediate GET /api/partner/tickets/tkt_fc91fdc0 -> HTTP 200 | body={"ticketId":"tkt_fc91fdc0","code":"JCCJTBV2","eventId":"evt_a24c10ad","status":"pending","checkedIn":false}
  After 6s  GET /api/partner/tickets/tkt_fc91fdc0 -> HTTP 200 | body={"ticketId":"tkt_fc91fdc0","code":"JCCJTBV2","eventId":"evt_a24c10ad","status":"confirmed","checkedIn":false}
  Not found (UUID)     -> HTTP 404 | body="{\"error\":\"ticket_not_found\"}"
  Not found (non-UUID) -> HTTP 404 | body="{\"error\":\"ticket_not_found\"}"
  ```
  Ingresso válido retornou HTTP `200` com todos os campos obrigatórios (`ticketId`, `code`, `eventId`, `status` e booleano `checkedIn`); ingressos inexistentes retornaram HTTP `404` com corpo exato `{"error":"ticket_not_found"}`.
- **Veredito:** APROVADO

### Item F03-IT06: Cross-feature F03 → F04: processamento assíncrono e liberação de vaga via API (`XF-05` / R05, R06, R07, R08)
- **Procedimento:** Criado e publicado evento `Eval-F03-IT06-1796344087` (`evt_b42185be`, lotação `1`, preço `120.00`). Efetuada compra via API com cartão lento de recusa `4000000000000004` em `t=0.0s`. Verificados `availableSeats`, status do ingresso e resposta `409 sold_out` em `t=1.0s` e `t=15.0s` (antes de 30s). Aguardada espera real até `t=45.0s` e reconsultados `GET /api/partner/tickets/{id}` e `GET /api/partner/events`. Adicionalmente, executado teste de concorrência de `XF-05` com 30 compras simultâneas em evento dedicado de 5 vagas (`Eval-F03-Conc-1796344087`).
- **Evidência:**
  ```text
  Created & published event evt_b42185be: availableSeats=1
  [t=0.0s]  POST purchase (card 0004) -> HTTP 202 in 0ms | body={"ticketId":"tkt_1ac709b7","code":"N9Y8CDYU","status":"pending"}
  [t=1.0s]  availableSeats=0, ticket(HTTP 200)={"ticketId":"tkt_1ac709b7","code":"N9Y8CDYU","eventId":"evt_b42185be","status":"pending","checkedIn":false}, 2nd_purchase=HTTP 409 {"error":"sold_out"}
  [t=15.0s] availableSeats=0, ticket(HTTP 200)={"ticketId":"tkt_1ac709b7","code":"N9Y8CDYU","eventId":"evt_b42185be","status":"pending","checkedIn":false}
  Waiting 30.0s more to reach t=45s...
  [t=45.0s] availableSeats=1, ticket(HTTP 200)={"ticketId":"tkt_1ac709b7","code":"N9Y8CDYU","eventId":"evt_b42185be","status":"declined","checkedIn":false}
  ```
  Evidência adicional de concorrência (`XF-05` — 30 requisições simultâneas em evento de lotação 5):
  ```text
  Results: 202=5, 409(sold_out)=25, others=[], availableSeats=0
  ```
- **Veredito:** APROVADO

---

## Conclusão

Todos os 6 itens contratuais (`F03-IT01` a `F03-IT06`), incluindo os critérios cross-feature `XF-02` e `XF-05` (com espera real de 45s para o cartão `4000000000000004` e disputa concorrente de 30 compras em 5 vagas) e os testes unitários com detector de corrida (`-race`), foram verificados com evidências reais e **APROVADOS** no commit `6965524`.
