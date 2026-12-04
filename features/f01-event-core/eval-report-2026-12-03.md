# Evaluation Report: F01 - Event Core & Organizer Access

- **Data da Avaliação:** `2026-12-04T00:28:20Z` (`2026-12-03T21:28:20-03:00`)
- **Commit Avaliado:** `6965524`
- **Ferramenta de Avaliação:** `Antigravity CLI - Independent Evaluator Subagent`
- **Modelo Utilizado:** `Gemini (Contexto Isolado)`
- **Ambiente Alvo:** Container `app:8080` na rede Docker `desafio-catraca_default` (equivalente a `http://localhost:8080`, seed carregada) + `go test -race` local
- **Status Geral:** **APROVADO**

---

## 1. Testes Automatizados (`go test -race`)

### Comando Executado
```bash
go test -race -v ./internal/service -run TestEvent && go test -race -v ./internal/handler -run TestOrganizer
```

### Evidência Observada
```text
=== RUN   TestEventCreationValidation
--- PASS: TestEventCreationValidation (0.00s)
PASS
ok  	catraca/internal/service	1.004s
=== RUN   TestOrganizerUnauthorizedAccessWithoutLogin
--- PASS: TestOrganizerUnauthorizedAccessWithoutLogin (0.00s)
PASS
ok  	catraca/internal/handler	1.005s
```

---

## 2. Verificação ao Vivo dos Itens do Contrato (`F01-IT01` a `F01-IT05`)

Script executado em isolamento contra a aplicação em execução:
```bash
docker run --rm --network desafio-catraca_default -v /tmp:/tmp golang:1.27-alpine go run /tmp/eval_f01.go
```

---

### `F01-IT01` — Data de início no passado é rejeitada na criação e edição (`F01-CA01` / R01)

- **Procedimento:**
  1. Autenticação como Organizador A (`POST /organizer/login` com `org_a@catraca.local` / `senha123` → `HTTP 303` para `/organizer/events`).
  2. Submissão de `POST /organizer/events/new` com cinco cenários inválidos: data no passado (`2026-12-03T00:28`), lotação `0`, lotação `-3`, preço `0` e preço `-10.00` (eventos prefixados com `Eval-F01-`).
  3. Verificação em `GET /organizer/events` de que nenhum dos eventos inválidos foi persistido.
  4. Criação de evento válido no futuro (`Eval-F01-EditCheck-002820`, `evt_f48e9ecc`, lotação `20`, preço `80.00`, local `Sala Original`) e submissão de `POST /organizer/events/evt_f48e9ecc/edit` com data no passado, lotação `0`, preço `0` e preço `-5.50`.
  5. Verificação em `GET /organizer/events/evt_f48e9ecc` de que os dados originais permaneceram inalterados.
- **Evidência Real:**
  - `POST /organizer/events/new` (data ontem): `HTTP 400` — `Erro ao criar evento: a data de início precisa estar no futuro`
  - `POST /organizer/events/new` (`capacity=0`): `HTTP 400` — `Erro ao criar evento: a lotação deve ser de no mínimo 1`
  - `POST /organizer/events/new` (`capacity=-3`): `HTTP 400` — `Erro ao criar evento: a lotação deve ser de no mínimo 1`
  - `POST /organizer/events/new` (`price=0`): `HTTP 400` — `Erro ao criar evento: o preço deve ser maior que zero`
  - `POST /organizer/events/new` (`price=-10.00`): `HTTP 400` — `Erro ao criar evento: o preço deve ser maior que zero`
  - `GET /organizer/events`: nenhum dos 5 nomes inválidos encontrado (`invalid_events_absent_list: true`).
  - `POST /organizer/events/evt_f48e9ecc/edit` (data ontem): `HTTP 400` — `Erro ao editar evento: a data de início precisa estar no futuro`
  - `POST /organizer/events/evt_f48e9ecc/edit` (`capacity=0`): `HTTP 400` — `Erro ao editar evento: a lotação deve ser de no mínimo 1`
  - `POST /organizer/events/evt_f48e9ecc/edit` (`price=0`): `HTTP 400` — `Erro ao editar evento: o preço deve ser maior que zero`
  - `POST /organizer/events/evt_f48e9ecc/edit` (`price=-5.50`): `HTTP 400` — `Erro ao editar evento: o preço deve ser maior que zero`
  - `GET /organizer/events/evt_f48e9ecc`: `HTTP 200`, preservando `Eval-F01-EditCheck-002820`, `Sala Original` e `80,00` (`valid_event_unchanged: true`).
- **Veredito:** **APROVADO**

---

### `F01-IT02` — Evento nasce como rascunho (`draft`) e só aparece após publicação (`F01-CA02` / R02)

- **Procedimento:**
  1. Como Organizador A, criação de `Eval-F01-Lifecycle-002820` via `POST /organizer/events/new` (`capacity=5`, `price=100.00`, `location=Auditório Central F01`) sem publicar.
  2. Inspeção antes da publicação em `GET /organizer/events/{id}`, vitrine `GET /`, `GET /api/partner/events` e tentativa de compra via `POST /api/partner/events/{id}/purchases`.
  3. Publicação via `POST /organizer/events/{id}/publish` e nova inspeção em gestão, vitrine e API de parceiros.
- **Evidência Real:**
  - Criação: `HTTP 303`, `Location: /organizer/events/evt_ba0e3de6`.
  - **Antes de publicar:**
    - `GET /organizer/events/evt_ba0e3de6`: `HTTP 200`, exibe status `draft`.
    - `GET /`: `HTTP 200`, evento ausente (`present_in_storefront: false`).
    - `GET /api/partner/events`: `HTTP 200`, evento ausente (`present_in_api: false`).
    - `POST /api/partner/events/evt_ba0e3de6/purchases`: `HTTP 404` — `{"error":"event_not_available"}`.
  - **Publicação:** `POST /organizer/events/evt_ba0e3de6/publish` → `HTTP 303`, `Location: /organizer/events/evt_ba0e3de6`.
  - **Após publicar:**
    - `GET /organizer/events/evt_ba0e3de6`: `HTTP 200`, exibe status `published`.
    - `GET /`: `HTTP 200`, evento visível na vitrine (`present_in_storefront: true`).
    - `GET /api/partner/events`: `HTTP 200`, evento retornado no array JSON:
      ```json
      {
        "id": "evt_ba0e3de6",
        "name": "Eval-F01-Lifecycle-002820",
        "startsAt": "2026-12-19T00:28:00+00:00",
        "priceCents": 10000,
        "availableSeats": 5
      }
      ```
- **Veredito:** **APROVADO**

---

### `F01-IT03` — Redução de lotação abaixo de ocupados é rejeitada; aumento e mudança de preço são aceitos (`F01-CA03` / R03, R05)

- **Procedimento:**
  1. No evento publicado `evt_ba0e3de6` (`capacity=5`, `price=100.00`), emissão de 2 ingressos aprovados (`tkt_f2ce7d18`, `tkt_362376ae` com cartão final `0001` → `confirmed`) e 1 ingresso pendente (`tkt_a573f9a0` com cartão lento final `0003` → `pending`), totalizando `3` vagas ocupadas (`pending + confirmed`) e `2` disponíveis.
  2. Tentativa de edição `POST /organizer/events/evt_ba0e3de6/edit` reduzindo `capacity` para `2` (`< 3` ocupados).
  3. Edição `POST /organizer/events/evt_ba0e3de6/edit` aumentando `capacity` para `8` e alterando `price` para `150.00`.
  4. Verificação do preço e vagas na API e da receita no painel antes e depois de emitir um 4º ingresso (`tkt_e9eb4f86`, cartão `0001`) ao novo preço.
- **Evidência Real:**
  - Antes da edição: `GET /api/partner/events` reportou `priceCents: 10000`, `availableSeats: 2` (`5 - 3`).
  - Redução para `capacity=2`: `HTTP 400` — `Erro ao editar evento: a lotação não pode ser menor que as vagas ocupadas`; `GET /api/partner/events` manteve `availableSeats: 2` e `priceCents: 10000`.
  - Aumento para `capacity=8` e `price=150.00`: `HTTP 303`, `Location: /organizer/events/evt_ba0e3de6` → `GET /organizer/events/evt_ba0e3de6` retornou `HTTP 200`.
  - `GET /api/partner/events` após edição: `{"id":"evt_ba0e3de6","priceCents":15000,"availableSeats":5}` (`8 - 3`).
  - Receita no painel imediatamente após a mudança de preço: `R$ 200,00` (2 ingressos confirmados emitidos a `R$ 100,00` mantiveram o preço histórico).
  - Após confirmação do 4º ingresso (`tkt_e9eb4f86`, emitido após a edição) com `tkt_a573f9a0` ainda `pending`: Receita no painel = `R$ 350,00` (`100,00 + 100,00 + 150,00`).
- **Veredito:** **APROVADO**

---

### `F01-IT04` — Página de gestão dedicada por evento (`F01-CA04` / R04)

- **Procedimento:**
  1. Como Organizador A, acesso a `GET /organizer/events/evt_ba0e3de6` nos estados `draft` e `published`, inspecionando a presença dos dados do evento, painel de métricas, formulário de check-in, ações de publicação/cancelamento e formulário de edição.
- **Evidência Real:**
  - `GET /organizer/events/evt_ba0e3de6` em `draft`: `HTTP 200`, contém `action="/organizer/events/evt_ba0e3de6/publish"`.
  - `GET /organizer/events/evt_ba0e3de6` em `published`: `HTTP 200`, contém:
    - Dados do evento: `Eval-F01-Lifecycle-002820`, `Auditório Central F01`, `100,00`, lotação, data e status.
    - Painel de métricas completo: rótulos `Confirmados`, `Pendentes`, `Check-ins`, `Vagas disponíveis`, `Receita` e `Estornados`.
    - Formulário de check-in: `action="/organizer/events/evt_ba0e3de6/checkin"`.
    - Ação de cancelamento: `action="/organizer/events/evt_ba0e3de6/cancel"`.
    - Formulário de edição: `action="/organizer/events/evt_ba0e3de6/edit"`.
- **Veredito:** **APROVADO**

---

### `F01-IT05` — Isolamento multi-tenant e bloqueio de participante/visitante (`F01-CA05` / R13)

- **Procedimento:**
  1. **Organizador B** (`org_b@catraca.local` / `senha123`): acesso a `GET /organizer/events`, acesso direto a `GET /organizer/events/evt_ba0e3de6` (evento do Organizador A) e tentativas extras de mutação (`POST /edit`, `/publish`, `/cancel`, `/checkin`).
  2. **Participante logado** (`user@catraca.local` / `senha123` via `POST /login`): acesso a `GET /organizer/events`, `GET /organizer/events/new`, `GET /organizer/events/evt_ba0e3de6` e tentativa de login em `POST /organizer/login`.
  3. **Visitante deslogado**: acesso a `GET /organizer/events`, `GET /organizer/events/new` e `GET /organizer/events/evt_ba0e3de6`.
- **Evidência Real:**
  - **Organizador B:**
    - `GET /organizer/events` → `HTTP 200`, `evt_ba0e3de6` / `Eval-F01-Lifecycle-002820` ausente (`e1_absent_in_list: true`).
    - `GET /organizer/events/evt_ba0e3de6` → `HTTP 403 Forbidden`, body `Acesso negado a este evento`, sem nenhum dado de E1 vazado (`direct_get_no_leak: true`).
    - Checagem extra nas rotas POST de mutação (`/edit`, `/publish`, `/cancel`, `/checkin`): todas rejeitadas pelo domínio (`ErrUnauthorizedAccess`, HTTP `400`), sem alterar o evento nem vazar dados.
  - **Participante logado:**
    - `GET /organizer/events` → `HTTP 303`, `Location: /organizer/login`, sem vazamento (`list_no_leak: true`).
    - `GET /organizer/events/evt_ba0e3de6` → `HTTP 403 Forbidden`, body `Acesso proibido`, sem vazamento (`direct_get_no_leak: true`).
    - `GET /organizer/events/new` → `HTTP 303`, `Location: /organizer/login`.
    - `POST /organizer/login` com credenciais de participante → `HTTP 401 Unauthorized`.
  - **Visitante deslogado:**
    - `GET /organizer/events` → `HTTP 303`, `Location: /organizer/login`, sem vazamento (`list_no_leak: true`).
    - `GET /organizer/events/evt_ba0e3de6` → `HTTP 403 Forbidden`, body `Acesso proibido`, sem vazamento (`direct_get_no_leak: true`).
    - `GET /organizer/events/new` → `HTTP 303`, `Location: /organizer/login`.
- **Observação Técnica (não-bloqueante para o contrato):**
  - Nas rotas de mutação `POST /organizer/events/{id}/edit|publish|cancel|checkin`, quando um segundo organizador autenticado (Organizador B) tenta operar um evento de Organizador A, a operação é bloqueada com sucesso na camada de serviço (`domain.ErrUnauthorizedAccess`), mas o handler HTTP retorna `400 Bad Request` em vez de `403 Forbidden`. Todos os requisitos do contrato `F01-IT05` (`403` na URL direta, ausência na listagem, bloqueio sem vazamento) estão integralmente atendidos.
- **Veredito:** **APROVADO**

---

## 3. Resumo de Conformidade

| Item | Critério PRD | Resultado |
| :--- | :--- | :--- |
| `F01-IT01` | `F01-CA01` (R01) | **APROVADO** |
| `F01-IT02` | `F01-CA02` (R02) | **APROVADO** |
| `F01-IT03` | `F01-CA03` (R03, R05) | **APROVADO** |
| `F01-IT04` | `F01-CA04` (R04) | **APROVADO** |
| `F01-IT05` | `F01-CA05` (R13) | **APROVADO** |
