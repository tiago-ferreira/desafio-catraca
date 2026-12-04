# Relatório de Avaliação Independente: F05 — Operations, Check-in & Cancellation Cascade

- **Feature:** `F05` (`features/f05-operations/`)
- **Data da Avaliação:** `2026-12-04T00:29:32Z` (`2026-12-03T21:29:32-03:00`)
- **Commit Avaliado:** `6965524`
- **Ferramenta de Avaliação:** `Antigravity CLI - Independent Evaluator Subagent`
- **Modelo Utilizado:** `Gemini (Contexto Isolado)`
- **Contrato de Referência:** `features/f05-operations/contract.md`
- **Status Geral:** **APROVADO** (5/5 itens do contrato aprovados + testes unitários Go `-race` aprovados)

---

## 1. Ambiente e Execução

1. **Testes Unitários Go (com detector de concorrência `-race`):**
   - Comando:
     ```bash
     go test -race -v ./internal/service -run 'TestOperations|TestCheckIn|TestCancel|TestDashboard' && go test -race -v ./internal/handler -run 'TestOrganizer'
     ```
   - Evidência:
     ```text
     === RUN   TestCheckInPrecedenceMock
     --- PASS: TestCheckInPrecedenceMock (0.00s)
     PASS
     ok  	catraca/internal/service	1.005s
     === RUN   TestOrganizerUnauthorizedAccessWithoutLogin
     --- PASS: TestOrganizerUnauthorizedAccessWithoutLogin (0.00s)
     PASS
     ok  	catraca/internal/handler	(cached)
     ```

2. **Execução Ao Vivo contra o Servidor em Execução (`http://app:8080` na rede Docker `desafio-catraca_default`):**
   - Comando:
     ```bash
     docker run --rm --network desafio-catraca_default -v /tmp:/tmp golang:1.27-alpine go run /tmp/eval_f05.go
     ```
   - Eventos criados com prefixo isolado `Eval-F05-` (execução `ts=1796344110`, `utc=2026-12-04T00:28:30Z`):
     - `E1`: `evt_253f070b` (`Eval-F05-E1-1796344110`)
     - `E2`: `evt_d89d5cba` (`Eval-F05-E2-1796344110`)
     - `E3`: `evt_965970bc` (`Eval-F05-E3-1796344110`)
     - `E4` (auxiliar XF-07 vitrine): `Eval-F05-E4-1796344110`
   - Exit code: `0`.

---

## 2. Verificação Item a Item do Contrato

### F05-IT01 — Check-in aplica ordem estrita de precedência R10 (vitrine e API)
- **Critérios PRD:** `F05-CA01`, `XF-07`, `XF-08` (R09, R10)
- **Procedimento:**
  1. Em `E1` (`evt_253f070b`, publicado), foram emitidos:
     - `C1` (`LM8J5KXT`): ingresso confirmado comprado via vitrine (`/events/evt_253f070b/buy`, cartão `0001`), confirmado em `/my-tickets`.
     - `C2` (`V8NZH7F9`, `tkt_105dacf3`): ingresso recusado comprado via API (cartão `0002`, `status: "declined"`).
     - `T_api2` (`LENEBXWF`, `tkt_cec5c37a`): ingresso confirmado comprado via API (cartão `0001`).
  2. Em `E2` (`evt_d89d5cba`), foi emitido `C3` (`UJU9T3KP`), ingresso confirmado de outro evento.
  3. Submetidos ao `POST /organizer/events/evt_253f070b/checkin`: `C1` (1ª vez), `C1` (2ª vez), `C2`, `ZZZZZZZZ`, `C3` e `T_api2` (`LENEBXWF`).
  4. Em `E3` cancelado (`evt_965970bc`), submetidos ao `POST /organizer/events/evt_965970bc/checkin`: `C6` (`WRQTS8CW`, ingresso originalmente confirmado pertencente a `E3`) e `ZZZZZZZZ` (verificando precedência Regra 1 > Regra 2).
- **Evidência Real:**
  ```text
  [F05-IT01] E1 check-in C1 (1st, vitrine confirmed): http=303 msg="Entrada liberada" Check-ins=1
  [F05-IT01] E1 check-in C1 (2nd, already used):      http=303 msg="Ingresso já utilizado" Check-ins=1
  [F05-IT01] E1 check-in C2 (declined):               http=303 msg="Ingresso não confirmado"
  [F05-IT01] E1 check-in ZZZZZZZZ (nonexistent):      http=303 msg="Ingresso inválido para este evento"
  [F05-IT01] E1 check-in C3 (other event E2):         http=303 msg="Ingresso inválido para este evento"
  [XF-08] API ticket T_api2 check-in: http=303 msg="Entrada liberada" Check-ins=2 GET_ticket={"ticketId":"tkt_cec5c37a","code":"LENEBXWF","eventId":"evt_253f070b","status":"confirmed","checkedIn":true}
  [F05-IT01] Cancelled E3 check-in C6:       http=303 msg="Evento cancelado"
  [F05-IT01] Cancelled E3 check-in ZZZZZZZZ: http=303 msg="Ingresso inválido para este evento"
  ```
- **Veredito:** **APROVADO**

---

### F05-IT02 — Cancelamento irreversível em cascata (<= 10s) e bloqueio pós-cancelamento
- **Critérios PRD:** `F05-CA02`, `XF-06`, `XF-07`, `XF-08` (R11)
- **Procedimento:**
  1. Criado e publicado `E3` (`evt_965970bc`, `Eval-F05-E3-1796344110`, lotação 5, R$ 120,00).
  2. Comprado `T6` (`tkt_b8ccf745`, código `WRQTS8CW`, cartão `0001`) e aguardada confirmação (`status: "confirmed"`).
  3. Comprado `T5` (`tkt_83957bf8`, código `QMVYKZBN`, cartão `0003` — delay 30–40s) e confirmado estado inicial `status: "pending"`.
  4. Antes de 30s (`+0.00s` após compra de `T5`), executado `POST /organizer/events/evt_965970bc/cancel`.
  5. Medido tempo de cascata em `T6` e `T5`, verificada remoção de `E3` da vitrine (`GET /`) e da API (`GET /api/partner/events`), tentativa de compra pós-cancelamento (`POST /api/partner/events/evt_965970bc/purchases`), ocultação do formulário de edição em `GET /organizer/events/evt_965970bc`, e rejeição de `POST /edit` e `POST /publish`.
  6. Em `E4` auxiliar (`Eval-F05-E4-1796344110`), validado que ingresso confirmado da vitrine passa a exibir `estornado` em `/my-tickets` após cancelamento (`XF-07`).
- **Evidência Real:**
  ```text
  [F05-IT02] T6=tkt_b8ccf745 (code=WRQTS8CW) confirmed: {"ticketId":"tkt_b8ccf745","code":"WRQTS8CW","eventId":"evt_965970bc","status":"confirmed","checkedIn":false}
  [F05-IT02] T5=tkt_83957bf8 (code=QMVYKZBN) pending at t=+0.00s: {"ticketId":"tkt_83957bf8","code":"QMVYKZBN","eventId":"evt_965970bc","status":"pending","checkedIn":false}
  [F05-IT02] Cancel E3 at +0.00s after T5 buy -> cascade done in 0.001s | T6={"ticketId":"tkt_b8ccf745","code":"WRQTS8CW","eventId":"evt_965970bc","status":"refunded","checkedIn":false} | T5={"ticketId":"tkt_83957bf8","code":"QMVYKZBN","eventId":"evt_965970bc","status":"cancelled","checkedIn":false}
  [F05-IT02] Vitrine contains E3=false | Partner API (http=200) contains E3=false
  [F05-IT02] POST purchase on cancelled E3: http=404 body={"error":"event_not_available"}
  [F05-IT02] E3 editFormHidden=true | POST /edit=400("Erro ao editar evento: evento já cancelado não pode ser editado") | POST /publish=400("Erro ao publicar: evento já cancelado não pode ser editado")
  [XF-07] Storefront E4 ticket status after cancel: "estornado"
  ```
- **Veredito:** **APROVADO**

---

### F05-IT03 — Imunidade pós-cancelamento a resposta tardia do gateway (45s)
- **Critérios PRD:** `F05-CA02`, `XF-09` (R08, R11, R12)
- **Procedimento:**
  1. Aguardados mais de 45 segundos (`+46.02s`) desde a compra de `T5` (`tkt_83957bf8`, cartão `0003`, cujo gateway assíncrono responde aprovação em 30–40s).
  2. Consultado `GET /api/partner/tickets/tkt_83957bf8`, `GET /api/partner/tickets/tkt_b8ccf745` e o painel de gestão `GET /organizer/events/evt_965970bc`.
- **Evidência Real:**
  ```text
  [F05-IT03] At +46.02s after T5 purchase:
  [F05-IT03] GET /api/partner/tickets/tkt_83957bf8 -> http=200 {"ticketId":"tkt_83957bf8","code":"QMVYKZBN","eventId":"evt_965970bc","status":"cancelled","checkedIn":false}
  [F05-IT03] GET /api/partner/tickets/tkt_b8ccf745 -> http=200 {"ticketId":"tkt_b8ccf745","code":"WRQTS8CW","eventId":"evt_965970bc","status":"refunded","checkedIn":false}
  [F05-IT03] E3 Dashboard at 45s+: {"status":"cancelled","Confirmados":"0","Pendentes":"0","Check-ins":"0","Vagas disponíveis":"0","Receita":"R$ 0,00","Estornados":"1"}
  ```
- **Veredito:** **APROVADO**

---

### F05-IT04 — Painel de gestão com contadores exatos e receita com preço histórico
- **Critérios PRD:** `F05-CA03`, `XF-07`, `XF-08` (R03, R05, R12)
- **Procedimento:**
  1. Em `E1` (`evt_253f070b`), criado com lotação `2` e preço `R$ 100,00`, realizadas 2 vendas confirmadas: 1 pela vitrine (`C1 = LM8J5KXT`) e 1 pela API (`T_api1 = tkt_677e5ce0`).
  2. Editado `E1` para preço `R$ 150,00` e lotação `3` (`POST /organizer/events/evt_253f070b/edit` → HTTP `303`).
  3. Realizada 1 venda recusada via API (`T2 = tkt_105dacf3`, cartão `0002`, `declined`, liberando a vaga sem afetar receita/confirmados) e 1 venda confirmada via API ao novo preço de `R$ 150,00` (`T_api2 = tkt_cec5c37a`, cartão `0001`).
  4. Conferido o painel `GET /organizer/events/evt_253f070b` antes e após o check-in de `C1`.
- **Evidência Real:**
  ```text
  [F05-IT04] E1 Dashboard BEFORE check-in: {"status":"published","Confirmados":"3","Pendentes":"0","Check-ins":"0","Vagas disponíveis":"0","Receita":"R$ 350,00","Estornados":"0"}
  [F05-IT04] E1 Dashboard AFTER C1 check-in: {"status":"published","Confirmados":"3","Pendentes":"0","Check-ins":"1","Vagas disponíveis":"0","Receita":"R$ 350,00","Estornados":"0","checkInResult":"Entrada liberada"}
  ```
  *(Receita histórica verificada: `2 × R$ 100,00 + 1 × R$ 150,00 = R$ 350,00`; `Confirmados` permanece `3` após check-in.)*
- **Veredito:** **APROVADO**

---

### F05-IT05 — Cross-feature F01 → F05: isolamento operacional por organizador
- **Critérios PRD:** `XF-06` (R04, R13)
- **Procedimento:**
  1. Autenticado como Organizador B (`org_b@catraca.local`), tentadas as operações sobre o evento `E1` (`evt_253f070b`, pertencente ao Organizador A):
     - `GET /organizer/events/evt_253f070b`
     - `POST /organizer/events/evt_253f070b/checkin` (com código válido `LENEBXWF` de `T_api2`)
     - `POST /organizer/events/evt_253f070b/cancel`
  2. Repetidas as mesmas 3 tentativas como Participante autenticado e como Visitante anônimo.
  3. Verificada ausência de vazamento de dados (nome e receita de `E1` ausentes nas respostas negadas) e integridade do estado de `E1` e `T_api2` após as tentativas.
- **Evidência Real:**
  ```text
  [F05-IT05] OrgB: GET=403("Acesso negado a este evento") POST/checkin=400("Erro no check-in: acesso não autorizado a este evento") POST/cancel=400("Erro ao cancelar evento: acesso não autorizado a este evento")
  [F05-IT05] Participant: GET=403("Acesso proibido") POST/checkin=403("Acesso proibido") POST/cancel=403("Acesso proibido")
  [F05-IT05] Visitor: GET=403("Acesso proibido") POST/checkin=403("Acesso proibido") POST/cancel=403("Acesso proibido")
  [F05-IT05] Post-check E1: status=published checkIns=1 noLeak=true T_api2={"ticketId":"tkt_cec5c37a","code":"LENEBXWF","eventId":"evt_253f070b","status":"confirmed","checkedIn":false}
  ```
- **Veredito:** **APROVADO**

---

## 3. Resumo Final

| Item | Descrição | Veredito |
| :--- | :--- | :--- |
| **F05-IT01** | Check-in com precedência estrita R10 (vitrine e API) | **APROVADO** |
| **F05-IT02** | Cancelamento irreversível em cascata (<= 10s) e bloqueio pós-cancelamento | **APROVADO** |
| **F05-IT03** | Imunidade pós-cancelamento a resposta tardia do gateway (45s) | **APROVADO** |
| **F05-IT04** | Painel de gestão com contadores exatos e receita com preço histórico | **APROVADO** |
| **F05-IT05** | Isolamento operacional por organizador (F01 → F05) | **APROVADO** |
