# Relatório de Avaliação Independente: F04 - Payment Gateway & Concurrency Control

- **Data da Avaliação:** `2026-12-04T00:29:30Z` (`2026-12-03T21:29:30-03:00`)
- **Commit Avaliado:** `6965524`
- **Contrato Verificado:** `features/f04-payment-gateway/contract.md`
- **Referência de Requisitos:** `PRD.md` (`F04-CA01`, `F04-CA02`, `F04-CA03`, `XF-03`, `XF-04`, `XF-05`, `XF-09` — regras R03, R05, R06, R07, R08, R11)
- **Ferramenta de Avaliação:** `Antigravity CLI - Independent Evaluator Subagent`
- **Modelo Utilizado:** `Gemini (Contexto Isolado)`
- **Ambiente de Execução:** Aplicação ativa via Docker (`http://app:8080` na rede `desafio-catraca_default`, modo padrão de gateway simulado sem `GATEWAY_FAST_MODE`), verificada com `go test -race` e execução real ponta a ponta via `docker run --rm --network desafio-catraca_default -v /tmp:/tmp golang:1.27-alpine go run /tmp/eval_f04.go` (`RUN_ID=1796344116`).
- **Status Geral:** **APROVADO**

---

## Resumo dos Vereditos

| Item | Descrição | Critério PRD | Veredito |
| :--- | :--- | :--- | :--- |
| **F04-IT01** | Concorrência atômica sob 30 compras simultâneas (2 rodadas) | `F04-CA01`, `XF-05` (R05, R07) | **APROVADO** |
| **F04-IT02** | Cross-feature F01 → F04: congelamento de preço e restrição de lotação | `XF-03` (R03, R05, R07) | **APROVADO** |
| **F04-IT03** | Gateway simulado: cartões rápidos (`0001`, `0002`, outros) | `F04-CA02`, `XF-04` (R06, R08) | **APROVADO** |
| **F04-IT04** | Gateway simulado: cartões lentos (`0003`, `0004`) | `F04-CA02`, `XF-05` (R05, R08) | **APROVADO** |
| **F04-IT05** | Cross-feature F04 → F05: imunidade a callback tardio após cancelamento | `F04-CA03`, `XF-09` (R08, R11) | **APROVADO** |

---

## Evidências Detalhadas por Item do Contrato

### F04-IT01 — Concorrência atômica sob 30 compras simultâneas (2 rodadas)

- **Procedimento:**
  1. Autenticação como Organizador A (`org_a@catraca.local` / `senha123`) via `POST /organizer/login` (`HTTP 303`, `Location=/organizer/events`).
  2. Criação e publicação de dois eventos novos com lotação `5` e preço `R$ 100,00` cada: `Eval-F04-Concurrency-R1-1796344116` (`evt_3a4bb1aa`) e `Eval-F04-Concurrency-R2-1796344116` (`evt_d2341000`).
  3. Em cada rodada, disparo simultâneo de 30 goroutines sincronizadas por barreira de canal (`close(startCh)`) contra `POST /api/partner/events/{id}/purchases` com `X-Api-Key: catraca_partner_secret_key`, e-mails únicos e cartão `4000000000000001`.
  4. Contagem exata de códigos HTTP, corpos JSON e unicidade de `ticketId`/`code`, seguida da consulta ao painel `/organizer/events/{id}` e à API `GET /api/partner/events` após a confirmação do gateway.
- **Evidência Real:**
  ```text
  [IT01 Rodada 1] eventId=evt_3a4bb1aa HTTP_202=5 (pending=5 uniqueIds=5 uniqueCodes=5) HTTP_409=25 (sold_out=25) other=0
  [IT01 Rodada 2] eventId=evt_d2341000 HTTP_202=5 (pending=5 uniqueIds=5 uniqueCodes=5) HTTP_409=25 (sold_out=25) other=0
  [IT01 Rodada 1 painel apos 13.2s] {"status":"published","confirmed":"5","pending":"0","checkIns":"0","availableSeats":"0","revenue":"R$ 500,00","refunded":"0"} | api_availableSeats=0
  [IT01 Rodada 2 painel apos 13.2s] {"status":"published","confirmed":"5","pending":"0","checkIns":"0","availableSeats":"0","revenue":"R$ 500,00","refunded":"0"} | api_availableSeats=0
  ```
- **Veredito:** **APROVADO** — Em ambas as rodadas de 30 requisições simultâneas, exatamente 5 foram aceitas (`202 pending`, com 5 IDs e 5 códigos únicos) e 25 foram rejeitadas (`409 {"error":"sold_out"}`), sem qualquer overselling; após a confirmação assíncrona, ambos os painéis registraram `Confirmados: 5`, `Pendentes: 0`, `Vagas disponíveis: 0` e `Receita: R$ 500,00`.

---

### F04-IT02 — Cross-feature F01 → F04: congelamento de preço e restrição de lotação

- **Procedimento:**
  1. Criação e publicação do evento `Eval-F04-PriceLock-1796344116` (`evt_b73bb6e9`) com lotação `2` e preço `R$ 100,00`.
  2. Compra de 2 ingressos via API com cartão `4000000000000001` sob o preço inicial de R$ 100,00 (ocupando 2 de 2 vagas).
  3. Tentativa de edição via `POST /organizer/events/evt_b73bb6e9/edit` reduzindo lotação para `1` (abaixo das 2 vagas ocupadas).
  4. Edição aumentando lotação para `3` e alterando o preço para `R$ 150,00`.
  5. Verificação imediata via `GET /api/partner/events`, compra imediata da 3ª vaga (`202`) e tentativa de 4ª compra (`409 sold_out`).
  6. Conferência final do painel `/organizer/events/evt_b73bb6e9` após confirmação dos 3 ingressos (esperado: 2 × R$ 100,00 + 1 × R$ 150,00 = `R$ 350,00`).
- **Evidência Real:**
  ```text
  [IT02 compras R$100] p1=HTTP 202 {"ticketId":"tkt_98457185","code":"VERVVNRF","status":"pending"} | p2=HTTP 202 {"ticketId":"tkt_656ce6ff","code":"TH685NP9","status":"pending"}
  [IT02 reduzir lotacao 2->1] HTTP 400 body=Erro ao editar evento: a lotação não pode ser menor que as vagas ocupadas
  [IT02 aumentar lotacao 2->3 e preco 100->150] HTTP 303 Location=/organizer/events/evt_b73bb6e9
  [IT02 API apos edicao] priceCents=15000 availableSeats=1
  [IT02 compra 3a vaga R$150] p3=HTTP 202 {"ticketId":"tkt_44b46a3f","code":"AJWVLFH6","status":"pending"} | p4=HTTP 409 {"error":"sold_out"}
  [IT02 painel apos 13.1s] {"status":"published","confirmed":"3","pending":"0","checkIns":"0","availableSeats":"0","revenue":"R$ 350,00","refunded":"0"}
  ```
- **Veredito:** **APROVADO** — Redução de lotação abaixo das vagas ocupadas rejeitada com `HTTP 400`; aumento de lotação liberou imediatamente 1 vaga comprável ao novo preço (`priceCents=15000`); a receita final preservou o preço histórico de cada ingresso (`R$ 350,00`).

---

### F04-IT03 — Gateway simulado: cartões rápidos (`0001`, `0002`, outros)

- **Procedimento:**
  1. Execução do teste unitário com detector de corrida: `go test -v -race ./internal/service/... -run TestPaymentGatewayDelaysAndOutcomes`.
  2. Criação e publicação do evento `Eval-F04-FastCards-1796344116` (`evt_8e8c13b1`) com lotação `3` e preço `R$ 50,00`.
  3. Cadastro e login de participante único (`eval_f04_buyer_1796344116@catraca.local`) na vitrine (`/register`, `/login`).
  4. Compra pela **vitrine** (`POST /events/evt_8e8c13b1/buy`) com cartão `4000000000000001`, verificando resposta imediata, status `pendente` em `/my-tickets` e redução imediata de `availableSeats` (`3 → 2`).
  5. Compras via **API** com `4000000000000001` (vaga 2) e `4000000000000002` (vaga 3, esgotando o evento e causando `409 sold_out` em nova tentativa).
  6. Após 6,5s (janela 2–5s), verificação de `confirmado` na vitrine, `confirmed` para `0001`, `declined` para `0002` e liberação imediata da vaga (`availableSeats: 0 → 1`).
  7. Compra via **API** com cartão "outro" (`4000000000009999`), verificando ocupação imediata (`availableSeats=0`) e, após 6,5s, recusa (`declined`) com liberação da vaga (`availableSeats=1`).
- **Evidência Real:**
  - Teste unitário (`go test -v -race ./internal/service/... -run TestPaymentGatewayDelaysAndOutcomes`):
    ```text
    === RUN   TestPaymentGatewayDelaysAndOutcomes
    --- PASS: TestPaymentGatewayDelaysAndOutcomes (0.00s)
    PASS
    ok  	catraca/internal/service	1.004s
    ```
  - Execução ao vivo (vitrine + API):
    ```text
    [IT03 buyer auth] email=eval_f04_buyer_1796344116@catraca.local register=303 login=303
    [IT03 vitrine 0001] POST /events/evt_8e8c13b1/buy -> HTTP 303 (1ms) Location=/my-tickets
    [IT03 vitrine imediato] /my-tickets HTTP 200 has_pendente=true availableSeats=2
    [IT03 API 0001] HTTP 202 (0ms) body={"ticketId":"tkt_f7617e64","code":"BTZRKAQH","status":"pending"}
    [IT03 API 0002 imediato] HTTP 202 (0ms) body={"ticketId":"tkt_cd57838f","code":"MB9DN2XV","status":"pending"} | availableSeats=0 | extra=HTTP 409 {"error":"sold_out"}
    [IT03 apos 6.5s]
      vitrine 0001 /my-tickets has_confirmado=true
      API 0001 ticket={"ticketId":"tkt_f7617e64","code":"BTZRKAQH","eventId":"evt_8e8c13b1","status":"confirmed","checkedIn":false}
      API 0002 ticket={"ticketId":"tkt_cd57838f","code":"MB9DN2XV","eventId":"evt_8e8c13b1","status":"declined","checkedIn":false}
      availableSeats apos recusa de 0002=1
    [IT03 API 9999 imediato] HTTP 202 (5ms) body={"ticketId":"tkt_de49f371","code":"FWCZ5MP5","status":"pending"} availableSeats=0
    [IT03 API 9999 apos 6.5s] ticket={"ticketId":"tkt_de49f371","code":"FWCZ5MP5","eventId":"evt_8e8c13b1","status":"declined","checkedIn":false} availableSeats=1
    ```
- **Veredito:** **APROVADO** — Teste unitário passou com `-race`; todas as compras responderam sem bloquear no gateway (0–5ms); `0001` aprovou na vitrine (`confirmado`) e na API (`confirmed`); `0002` e `9999` recusaram (`declined`) em 2–5s liberando a vaga ocupada.

---

### F04-IT04 — Gateway simulado: cartões lentos (`0003`, `0004`)

- **Procedimento:**
  1. Criação e publicação de `Eval-F04-Slow0004-1796344116` (`evt_573d1b89`, lotação `1`, `R$ 80,00`) e `Eval-F04-Slow0003-1796344116` (`evt_9ad71279`, lotação `1`, `R$ 80,00`).
  2. Disparo das compras via API em `t=0.00s` com `4000000000000004` e `4000000000000003`.
  3. Verificação imediata (`t≈0s`): ambas respondem `202 pending` em <= 1ms, `availableSeats=0`, e segunda tentativa no evento `0004` retorna `409 {"error":"sold_out"}`.
  4. Verificação intermediária antes de 30s (`t=10.01s`): ambos os ingressos permanecem `pending` com `availableSeats=0`.
  5. Verificação final após 45s (`t=45.51s`): `0004` transita para `declined` e libera `availableSeats=1`; `0003` transita para `confirmed` e mantém `availableSeats=0`.
- **Evidência Real:**
  ```text
  [IT04 0004 t=0.00s] POST purchase -> HTTP 202 (1ms) body={"ticketId":"tkt_bd5ad759","code":"K8MBFD69","status":"pending"}
  [IT04 0003 t=0.00s] POST purchase -> HTTP 202 (0ms) body={"ticketId":"tkt_061b80c7","code":"63MMYJRE","status":"pending"}
  [IT04 imediato] slow0004 availableSeats=0 | 2a compra HTTP 409 {"error":"sold_out"} | slow0003 availableSeats=0
  [IT04/IT05 mid-check t=10.01s (<30s)]
    0004: ticket={"ticketId":"tkt_bd5ad759","code":"K8MBFD69","eventId":"evt_573d1b89","status":"pending","checkedIn":false} availableSeats=0
    0003: ticket={"ticketId":"tkt_061b80c7","code":"63MMYJRE","eventId":"evt_9ad71279","status":"pending","checkedIn":false} availableSeats=0
  [IT04 0004 aos 45.51s] ticket={"ticketId":"tkt_bd5ad759","code":"K8MBFD69","eventId":"evt_573d1b89","status":"declined","checkedIn":false} availableSeats=1
  [IT04 0003 aos 45.51s] ticket={"ticketId":"tkt_061b80c7","code":"63MMYJRE","eventId":"evt_9ad71279","status":"confirmed","checkedIn":false} availableSeats=0
  ```
- **Veredito:** **APROVADO** — Cartões lentos `0004` e `0003` responderam imediatamente `202 pending`, ocuparam vaga e bloquearam novas compras antes dos 30s (`409 sold_out`), e após 45,51s concluíram exatamente como especificado (`0004 → declined` liberando `availableSeats=1`; `0003 → confirmed` mantendo `availableSeats=0`).

---

### F04-IT05 — Cross-feature F04 → F05: imunidade a callback tardio após cancelamento

- **Procedimento:**
  1. Criação e publicação de `Eval-F04-CancelImmunity-1796344116` (`evt_dfe6e86a`, lotação `2`, `R$ 90,00`).
  2. Compra via API em `t=0.00s` com cartão lento de aprovação `4000000000000003` (`tkt_541073f5`, `202 pending`).
  3. Cancelamento irreversível do evento pelo organizador antes dos 30s (`t=2.01s`) via `POST /organizer/events/evt_dfe6e86a/cancel` (`HTTP 303`).
  4. Consulta ao ingresso em até 10s (`t_cancel + 0.00s` e `t=10.01s`) confirmando transição para `cancelled`.
  5. Nova consulta após 45s (`t=45.51s`, depois da janela de 30–40s em que o gateway assíncrono aprovaria o cartão `0003`), conferindo também ausência em `GET /api/partner/events` e métricas do painel.
- **Evidência Real:**
  ```text
  [IT05 0003 t=0.00s] POST purchase -> HTTP 202 (0ms) body={"ticketId":"tkt_541073f5","code":"KZ98W7WL","status":"pending"}
  [IT05 cancel t=2.01s] POST /organizer/events/evt_dfe6e86a/cancel -> HTTP 303 Location=/organizer/events/evt_dfe6e86a
  [IT05 <=10s check] elapsed_since_cancel=0.00s ticket={"ticketId":"tkt_541073f5","code":"KZ98W7WL","eventId":"evt_dfe6e86a","status":"cancelled","checkedIn":false}
  [IT04/IT05 mid-check t=10.01s (<30s)]
    cancel_0003: ticket={"ticketId":"tkt_541073f5","code":"KZ98W7WL","eventId":"evt_dfe6e86a","status":"cancelled","checkedIn":false}
  [IT05 cancel_0003 aos 45.51s] ticket={"ticketId":"tkt_541073f5","code":"KZ98W7WL","eventId":"evt_dfe6e86a","status":"cancelled","checkedIn":false} in_partner_events=false dashboard={"status":"cancelled","confirmed":"0","pending":"0","checkIns":"0","availableSeats":"0","revenue":"R$ 0,00","refunded":"0"}
  ```
- **Veredito:** **APROVADO** — O ingresso passou a `cancelled` imediatamente após o cancelamento (< 10s) e permaneceu imutavelmente `cancelled` aos 45,51s, mesmo após o término do processamento assíncrono do cartão `0003`; o evento foi removido de `GET /api/partner/events` e o painel manteve `Confirmados: 0`, `Pendentes: 0`, `Vagas disponíveis: 0` e `Receita: R$ 0,00`.

---

## Conclusão

Todos os 5 itens contratuais (`F04-IT01` a `F04-IT05`) e critérios do PRD (`F04-CA01`, `F04-CA02`, `F04-CA03`, `XF-03`, `XF-04`, `XF-05`, `XF-09`) foram verificados com execução real em ambiente Docker ativo e teste unitário com `-race` no commit `6965524`, sem desvios. **Status final: APROVADO.**
