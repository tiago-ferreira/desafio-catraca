# PRD - Catraca: Plataforma de Venda de Ingressos para Eventos

## 1. Visão Geral

O **Catraca** é um MVP para emissão e gestão de ingressos para pequenos eventos (shows em bar, workshops e meetups). O produto oferece vitrine pública e área de compras para participantes, área administrativa multi-tenant para organizadores, API REST contratual para parceiros externos, motor de gateway de pagamento simulado assíncrono com controle atômico de concorrência, e operações de check-in, cancelamento irreversível em cascata e painel financeiro com preços históricos.

### Perfis de Uso
- **Visitante:** acessa a vitrine pública sem login.
- **Participante:** cria conta (nome, e-mail e senha), entra/sai, compra ingressos na vitrine e acompanha status e código em "Meus ingressos".
- **Organizador:** conta provisionada exclusivamente pela seed; cria, edita, publica, cancela e opera check-in/painel apenas dos próprios eventos.
- **Parceiro:** sistema externo autenticado via cabeçalho `X-Api-Key` consumindo a API de parceiros.

---

## 2. Features (ID, Provê e Consome)

### F01 — Event Core & Organizer Access
- **Pasta:** [`features/f01-event-core/`](features/f01-event-core/)
- **Responsabilidade:** Ciclo de vida de eventos (`draft`, `published`, `cancelled`), validação de criação/edição (data futura, lotação mínima, preço > 0, restrição de redução de lotação), autenticação de organizador e isolamento multi-tenant.
- **Consome:**
  - Infraestrutura base de banco de dados PostgreSQL (`users`, `events`) e contas de organizadores (Organizador A e B) provisionadas pela seed.
- **Provê:**
  - Autenticação/sessão de organizadores e bloqueio de acesso de visitantes/participantes à área de organizador.
  - CRUD e publicação de eventos com página de gestão dedicada (`/organizer/events/{id}`).
  - Consultas de domínio `ListPublishedEvents`, `GetAvailableSeats` e `GetEventForOrganizer` (isolamento por `organizer_id`).
  - Linha bloqueável em `events` (`id`, `capacity`, `price_cents`, `status`) para controle transacional.

### F02 — Storefront & Buyer Area
- **Pasta:** [`features/f02-storefront/`](features/f02-storefront/)
- **Responsabilidade:** Vitrine web pública de eventos disponíveis, cadastro/login/logout de participantes, compra de ingresso pela interface web e tela "Meus ingressos".
- **Consome:**
  - **De F01 (`DEP-01`):** `ListPublishedEvents`, `GetAvailableSeats` e dados públicos de eventos publicados e não cancelados.
- **Provê:**
  - Vitrine pública (`GET /`) com exibição de vagas disponíveis e estado `Ingressos esgotados`.
  - Autenticação e cadastro de participantes (`/register`, `/login`, `/logout`).
  - Ponto de criação de compra web (`POST /events/{id}/buy`) gerando `tickets` em estado `pending` com `user_id` e código único `code`.
  - Página "Meus ingressos" (`GET /my-tickets`) exibindo nome do evento, status (rótulo em português) e código.

### F03 — Partner API
- **Pasta:** [`features/f03-partner-api/`](features/f03-partner-api/)
- **Responsabilidade:** API REST de contrato fixo autenticada por `X-Api-Key` para listagem de eventos, compra de ingressos e consulta de ingressos de qualquer canal.
- **Consome:**
  - **De F01 (`DEP-02`):** `ListPublishedEvents`, `GetAvailableSeats` e estado/preço dos eventos publicados.
- **Provê:**
  - Middleware de autenticação `X-Api-Key` (`api_keys`) respondendo `401 {"error":"unauthorized"}` quando ausente ou inválida.
  - Endpoints contratuais: `GET /api/partner/events`, `POST /api/partner/events/{eventId}/purchases` e `GET /api/partner/tickets/{ticketId}`.
  - Criação de `tickets` via canal parceiro (`user_id = NULL`, código único, `status = pending`) e consulta unificada de ingressos de vitrine ou API.

### F04 — Payment Gateway & Concurrency Control
- **Pasta:** [`features/f04-payment-gateway/`](features/f04-payment-gateway/)
- **Responsabilidade:** Controle atômico de lotação sob alta concorrência (`SELECT ... FOR UPDATE`) e motor assíncrono de gateway de pagamento simulado por final do cartão.
- **Consome:**
  - **De F01 (`DEP-03`):** Tabela `events` (`capacity`, `status`, `price_cents`) bloqueada via `FOR UPDATE` e regra de cálculo de vagas ocupadas.
  - **De F02 (`DEP-04`):** Fluxo de compra da vitrine (`TicketService.CreatePurchase`) para reserva atômica e disparo assíncrono.
  - **De F03 (`DEP-05`):** Fluxo de compra da API (`PartnerService.Purchase`) para reserva atômica e disparo assíncrono.
- **Provê:**
  - Serialização transacional de reservas garantindo ausência de overselling (R07) e congelamento do `price_cents` vigente (R03).
  - Motor assíncrono `PaymentGateway.ProcessAsync` sem necessidade de chave externa, aplicando delays e desfechos por final do cartão (`0001`, `0002`, `0003`, `0004`, outros).
  - Atualização estritamente condicional `WHERE id = $ticket AND status = 'pending'`, preservando imutabilidade de status terminais pós-cancelamento (R08, R11).

### F05 — Operations, Check-in & Cancellation Cascade
- **Pasta:** [`features/f05-operations/`](features/f05-operations/)
- **Responsabilidade:** Check-in com precedência estrita de 5 regras, cancelamento irreversível de eventos com atualização em cascata em até 10s e painel de gestão com métricas e receita histórica.
- **Consome:**
  - **De F01 (`DEP-06`):** `GetEventForOrganizer`, ciclo de vida de eventos e página de gestão `/organizer/events/{id}`.
  - **De F02 (`DEP-07`):** Ingressos criados pela vitrine (`tickets` com `code`, `status`, `price_cents`, `checked_in`).
  - **De F03 (`DEP-08`):** Ingressos criados pela API de parceiros (`tickets` com `code`, `status`, `price_cents`, `checked_in`).
  - **De F04 (`DEP-09`):** Garantia de atualização condicional (`AND status = 'pending'`) no gateway assíncrono para imunidade a respostas tardias pós-cancelamento.
- **Provê:**
  - Validação sequencial de check-in (`POST /organizer/events/{id}/checkin`) com mensagens exatas de R10.
  - Cancelamento irreversível (`POST /organizer/events/{id}/cancel`) convertendo confirmados em `refunded` e pendentes em `cancelled` em até 10 segundos (R11).
  - Painel de métricas (`Confirmados`, `Pendentes`, `Check-ins`, `Vagas disponíveis`, `Receita` histórica e `Estornados`) na página de gestão (R12).

---

## 3. Grafo de Dependências e Waves

### Grafo de Dependências

```mermaid
flowchart TD
    F01["F01: Event Core & Organizer Access (Wave 1)"]
    F02["F02: Storefront & Buyer Area (Wave 2)"]
    F03["F03: Partner API (Wave 2)"]
    F04["F04: Payment Gateway & Concurrency (Wave 3)"]
    F05["F05: Operations, Check-in & Cancellation (Wave 4)"]

    F01 -->|DEP-01| F02
    F01 -->|DEP-02| F03
    F01 -->|DEP-03| F04
    F02 -->|DEP-04| F04
    F03 -->|DEP-05| F04
    F01 -->|DEP-06| F05
    F02 -->|DEP-07| F05
    F03 -->|DEP-08| F05
    F04 -->|DEP-09| F05
```

### Tabela de Dependências

| ID | Origem (Provê) | Destino (Consome) | Descrição da Interface | Critério Cross-Feature |
| :--- | :--- | :--- | :--- | :--- |
| **DEP-01** | F01 | F02 | Eventos publicados, preço vigente e vagas disponíveis para a vitrine | `XF-01` |
| **DEP-02** | F01 | F03 | Eventos publicados, preço vigente e vagas disponíveis para a API de parceiros | `XF-02` |
| **DEP-03** | F01 | F04 | Linha de `events` com lock `FOR UPDATE`, `capacity`, `status` e `price_cents` | `XF-03` |
| **DEP-04** | F02 | F04 | Compra pela vitrine submetida à reserva atômica e ao gateway assíncrono | `XF-04` |
| **DEP-05** | F03 | F04 | Compra pela API submetida à reserva atômica e ao gateway assíncrono | `XF-05` |
| **DEP-06** | F01 | F05 | Isolamento multi-tenant, bloqueio pós-cancelamento e página de gestão | `XF-06` |
| **DEP-07** | F02 | F05 | Ingressos da vitrine contabilizados no painel, check-in e cascata de cancelamento | `XF-07` |
| **DEP-08** | F03 | F05 | Ingressos da API contabilizados no painel, check-in e cascata de cancelamento | `XF-08` |
| **DEP-09** | F04 | F05 | Callback tardio do gateway ignora ingressos alterados pelo cancelamento | `XF-09` |

### Waves de Entrega

| Wave | Features | Modo de Execução | PRs Integrados na `main` |
| :--- | :--- | :--- | :--- |
| **Wave 0** | Harness, Docker, PostgreSQL, Seed e `AGENTS.md` | Sequencial (Fundação) | Commit base `6af5792` |
| **Wave 1** | **F01** (Event Core & Organizer Access) | Sequencial | PR #1 (`feature/f01-event-core`) |
| **Wave 2** | **F02** (Storefront) + **F03** (Partner API) | **Paralelo** (2 branches simultâneas) | PR #2 (`feature/f02-storefront`) e PR #3 (`feature/f03-partner-api`) |
| **Wave 3** | **F04** (Payment Gateway & Concurrency) | Sequencial | PR #4 (`feature/f04-payment-gateway`) |
| **Wave 4** | **F05** (Operations, Check-in & Cancellation) | Sequencial | PR #5 (`feature/f05-operations`) |

---

## 4. Critérios de Aceite por Feature (Rastreabilidade R01–R13)

### F01 — Event Core & Organizer Access
- **F01-CA01 (R01):** Ao criar ou editar um evento, o sistema exige nome, data e hora de início no futuro, local, lotação inteira >= 1 e preço em reais > 0; qualquer tentativa com data no passado é rejeitada.
- **F01-CA02 (R02):** Todo evento nasce com status rascunho (`draft`) e somente se torna visível e vendável após publicação (`published`) enquanto não cancelado.
- **F01-CA03 (R03, R05):** A edição impede reduzir a lotação para um valor inferior às vagas ocupadas (`pending` + `confirmed`), permite aumentar a lotação, e mudanças de preço aplicam-se apenas a compras posteriores.
- **F01-CA04 (R04):** Cada evento possui uma página de gestão com endereço (URL) próprio (`/organizer/events/{id}`) concentrando edição, publicação, cancelamento, check-in e painel.
- **F01-CA05 (R13):** Na área de organizador, cada organizador visualiza e opera exclusivamente os próprios eventos (na lista e por URL direta); participantes e visitantes não acessam a área de organizador nem veem dados de eventos.

### F02 — Storefront & Buyer Area
- **F02-CA01 (R02, R05, R07):** A vitrine pública lista apenas eventos publicados e não cancelados com suas vagas disponíveis; quando as vagas chegam a 0, exibe exatamente `Ingressos esgotados` e impede a compra.
- **F02-CA02 (R06):** Participantes podem criar conta (nome, e-mail e senha), entrar, sair e comprar 1 ingresso por compra com cartão de 16 dígitos; a compra nasce `pendente` (`pending`), ocupa vaga imediatamente e responde sem aguardar o gateway.
- **F02-CA03 (R09):** Cada ingresso possui código único; em "Meus ingressos", o participante visualiza nome do evento, status (`pendente`, `confirmado`, `recusado`, `cancelado`, `estornado`) e código de cada ingresso comprado.

### F03 — Partner API
- **F03-CA01 (R13):** As três rotas `/api/partner/*` exigem cabeçalho `X-Api-Key` válido; sem cabeçalho ou com chave inválida, todas respondem `401` com `{"error":"unauthorized"}`.
- **F03-CA02 (R02, R05):** `GET /api/partner/events` retorna HTTP `200` com array JSON contendo `id`, `name`, `startsAt`, `priceCents` e `availableSeats` exclusivamente de eventos publicados e não cancelados.
- **F03-CA03 (R06, R07):** `POST /api/partner/events/{eventId}/purchases` valida erros na ordem exata: corpo/e-mail/cartão inválido (`422` `invalid_request`), evento inexistente/rascunho/cancelado (`404` `event_not_available`), sem vaga (`409` `sold_out`); em sucesso responde `202` com `ticketId`, `code` e `status: "pending"`.
- **F03-CA04 (R09):** `GET /api/partner/tickets/{ticketId}` retorna HTTP `200` com `ticketId`, `code`, `eventId`, `status` e `checkedIn` para ingressos de qualquer canal, ou `404` com `{"error":"ticket_not_found"}` quando inexistente.

### F04 — Payment Gateway & Concurrency Control
- **F04-CA01 (R05, R07):** A reserva de vagas é atômica sob lock pessimista (`SELECT ... FOR UPDATE`), garantindo que vagas ocupadas nunca ultrapassem a lotação — em duas rodadas de 30 compras simultâneas em evento novo de lotação 5, exatamente 5 recebem `202` e 25 recebem `409` com `sold_out`.
- **F04-CA02 (R06, R08):** O gateway simulado opera sem chave externa e responde em segundo plano conforme os 4 últimos dígitos do cartão (`0001`: aprovado em 2–5s; `0002`: recusado em 2–5s; `0003`: aprovado em 30–40s; `0004`: recusado em 30–40s; qualquer outro: recusado em 2–5s); aprovação marca `confirmed` e recusa marca `declined` liberando a vaga.
- **F04-CA03 (R08, R11):** A transição assíncrona do gateway só atualiza ingressos que ainda estejam em `pending` (`WHERE id = $ticket AND status = 'pending'`), descartando respostas tardias para ingressos já cancelados ou estornados.

### F05 — Operations, Check-in & Cancellation Cascade
- **F05-CA01 (R10):** O check-in na página de gestão aplica a primeira condição verdadeira na ordem estrita: (1) código inexistente ou de outro evento → `Ingresso inválido para este evento`; (2) evento cancelado → `Evento cancelado`; (3) ingresso não confirmado → `Ingresso não confirmado`; (4) ingresso já utilizado → `Ingresso já utilizado`; (5) válido → `Entrada liberada` (marcando `checkedIn = true`).
- **F05-CA02 (R11):** O cancelamento de um evento publicado é irreversível (remove da vitrine e da API, rejeita compras com `404 event_not_available`, impede edição e republicação) e, em até 10 segundos, converte confirmados em `refunded` e pendentes em `cancelled`.
- **F05-CA03 (R03, R05, R12):** O painel de gestão contabiliza vendas da vitrine e da API com exatidão para `Confirmados` (inclusive com check-in), `Pendentes`, `Check-ins`, `Vagas disponíveis` (0 se cancelado), `Receita` (soma do preço histórico vigente em cada compra confirmada) e `Estornados`.

---

## 5. Critérios de Aceite Cross-Feature (1 por Dependência do Grafo)

- **XF-01 (`DEP-01: F01 -> F02` | R02, R05):** Um evento criado como rascunho em F01 permanece ausente da vitrine de F02; assim que publicado em F01, aparece imediatamente na vitrine de F02 com preço e `vagas disponíveis` refletindo a capacidade configurada.
- **XF-02 (`DEP-02: F01 -> F03` | R02, R05):** Um evento criado como rascunho em F01 não aparece em `GET /api/partner/events` de F03; após publicação em F01, aparece na API com `priceCents` e `availableSeats` idênticos ao estado mantido por F01.
- **XF-03 (`DEP-03: F01 -> F04` | R03, R05, R07):** As reservas atômicas de F04 congelam o `price_cents` vigente de F01 no momento da compra e ocupam vagas que bloqueiam redução de lotação abaixo dos ocupados em F01, enquanto o aumento de lotação em F01 libera imediatamente novas reservas em F04.
- **XF-04 (`DEP-04: F02 -> F04` | R06, R08, R09):** Uma compra concluída na vitrine de F02 com cartão final `0001` nasce `pendente` ocupando vaga e, processada de forma assíncrona por F04, passa a `confirmado` em até 5 segundos ao recarregar "Meus ingressos".
- **XF-05 (`DEP-05: F03 -> F04` | R05, R06, R07, R08):** Uma compra via API de F03 com cartão final `0004` ocupa vaga imediatamente (`availableSeats` reduzido), provoca `409 sold_out` enquanto pendente, e após 30–40s é marcada como `declined` por F04 liberando a vaga; sob 30 requisições simultâneas em 5 vagas, F03+F04 retornam exatamente 5x `202` e 25x `409`.
- **XF-06 (`DEP-06: F01 -> F05` | R04, R11, R13):** As rotas de painel, check-in e cancelamento de F05 respeitam o isolamento multi-tenant de F01 (organizador B, participante e visitante não acessam dados do evento de A), e cancelar um evento em F05 bloqueia edição e republicação em F01.
- **XF-07 (`DEP-07: F02 -> F05` | R09, R10, R11, R12):** Ingressos comprados pela vitrine de F02 são validados pelo código no check-in de F05 (`Entrada liberada` e depois `Ingresso já utilizado`), contam nas métricas/receita do painel de F05 e são estornados/cancelados em cascata quando o evento é cancelado em F05 (saindo também da vitrine de F02).
- **XF-08 (`DEP-08: F03 -> F05` | R09, R10, R11, R12):** Ingressos comprados pela API de F03 contam na lotação, no painel (incluindo receita com preço histórico), no check-in (inclusive detecção de código de outro evento) e na cascata de cancelamento de F05; após cancelamento em F05, o evento sai de `GET /api/partner/events` e compras em F03 respondem `404 event_not_available`.
- **XF-09 (`DEP-09: F04 -> F05` | R08, R11):** Quando um evento com compra pendente de cartão lento (`0003`) é cancelado em F05 antes de 30s, o ingresso passa a `cancelled` em até 10s e permanece `cancelled` mesmo passados 45s após a conclusão assíncrona do gateway F04.

---

## 6. Fora de Escopo

Os itens abaixo estão explicitamente **fora de escopo** deste MVP:
- Deploy em nuvem ou qualquer ambiente além da execução local via Docker.
- Integração com gateway de pagamento real, envio real de e-mails ou notificações push/SMS.
- Aplicativo mobile e requisitos estéticos ou de qualidade visual (design).
- Cadastro de contas de organizador pelo produto (organizadores existem apenas via seed).
- Compra de mais de um ingresso por transação, mapa de assentos numerados, cancelamento ou transferência de ingresso pelo participante.
- Atualização em tempo real (WebSockets/SSE/polling automático): recarregar a página para visualizar o novo status é suficiente.
- Gestão avançada de fusos horários (o fluxo utiliza datas com pelo menos um dia de folga).
