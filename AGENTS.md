# AGENTS.md - Catraca: Instruções para Agentes de IA

Este documento é a porta de entrada para agentes autônomos trabalhando no projeto **Catraca**.

---

## 1. Comandos do Harness

Todos os comandos de ambiente estão centralizados na pasta `bin/`:

- **Subir o ambiente:**
  ```bash
  bin/up
  ```
  Sobe containers Docker (`db` e `app`), aguarda a saúde dos serviços e roda o seed inicial.

- **Derrubar o ambiente:**
  ```bash
  bin/down
  ```
  Encerra todos os containers, remove redes e limpa os volumes, garantindo que nenhuma porta continue aberta.

- **Rodar os Gates de Qualidade:**
  ```bash
  bin/gates
  ```
  Executa testes automatizados (com detector de concorrência `-race`) e validações de integridade.

- **Popular Seed (idempotente):**
  ```bash
  bin/seed
  ```
  Cria Organizador A, Organizador B, Participante e Chave de API de Parceiro. Pode rodar repetidamente sem erro.

---

## 2. Endereços e Credenciais de Teste

- **Aplicação Web:** `http://localhost:8080` (`$WEB`)
- **API de Parceiros:** `http://localhost:8080` (`$API`)
- **Organizador A:** `org_a@catraca.local` / `senha123`
- **Organizador B:** `org_b@catraca.local` / `senha123`
- **Participante:** `user@catraca.local` / `senha123`
- **Chave de Parceiro (Header `X-Api-Key`):** `catraca_partner_secret_key`

---

## 3. Mapa de Artefatos

- **PRD (Features, Provê/Consome, Grafo de Dependências, Waves, Critérios R01–R13 e Cross-Feature, Fora de Escopo):** `PRD.md`
- **Pastas de Cada Feature (`spec.md`, `plan.md`, `contract.md` e relatórios imutáveis `eval-report*.md`):**
  - `features/f01-event-core/`
  - `features/f02-storefront/`
  - `features/f03-partner-api/`
  - `features/f04-payment-gateway/`
  - `features/f05-operations/`
- **Especificações Principais (OpenSpec Main Specs):** `openspec/specs/`
  - `event-management/spec.md`
  - `storefront/spec.md`
  - `partner-api/spec.md`
  - `payment-gateway/spec.md`
  - `event-operations/spec.md`
- **Artefatos OpenSpec Arquivados:** `openspec/changes/archive/2026-11-26-init-catraca-mvp/`
  - Proposta: `proposal.md`
  - Design Técnico: `design.md`
  - Tarefas: `tasks.md`
- **Arquivo de Estado do Projeto:** `project-state.json`

---

## 4. Regras Críticas do Brief (R01 a R13)

- **R01**: Eventos exigem data no futuro ao criar e editar. Lotação mínima 1, preço > 0.
- **R02**: Evento nasce como rascunho (`draft`). Somente publicado (`published`) e não cancelado vende e aparece.
- **R03**: Lotação nunca pode ficar menor que as vagas ocupadas. Mudança de preço vale só para compras futuras.
- **R04**: Página de gestão exclusiva por evento.
- **R05**: Vagas ocupadas = pendentes + confirmados. Vagas disponíveis = lotação - ocupadas (0 se cancelado).
- **R06**: Compra nasce pendente (`pending`), ocupa vaga imediatamente e responde sem esperar o gateway (HTTP 202).
- **R07**: Concorrência atômica. Sob compras simultâneas, vagas ocupadas nunca passam da lotação. Sem vaga -> HTTP 409 `sold_out`.
- **R08**: Gateway simulado por final do cartão. Aprova -> `confirmed`; recusa -> `declined` e libera vaga.
- **R09**: Código único por ingresso exibido em "Meus Ingressos".
- **R10**: Precedência estrita no check-in (1. Código inválido/outro evento, 2. Evento cancelado, 3. Não confirmado, 4. Já utilizado, 5. Entrada liberada).
- **R11**: Cancelamento irreversível. Em até 10s: pendentes -> `cancelled`, confirmados -> `refunded`. Resposta tardia do gateway não altera status!
- **R12**: Painel conta vendas, estornos e receita calculada com o preço histórico de cada compra.
- **R13**: Isolamento total: organizador só visualiza/opera os próprios eventos.
