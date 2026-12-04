# Catraca - Sistema de Venda de Ingressos para Eventos

O **Catraca** é uma plataforma robusta de emissão e gestão de ingressos para eventos (shows, workshops e meetups), desenvolvida em modo agente seguindo Spec-Driven Development (SDD), Harness Engineering e avaliação independente.

---

## 1. Como Rodar

### Pré-requisitos
- Linux ou macOS (no Windows, utilizar WSL2)
- Docker e Docker Compose
- Git
- Node.js LTS (para testes do avaliador na linha de comando)

### Comandos do Harness

- **Subir o ambiente:**
  ```bash
  bin/up
  ```
  Inicia os containers Docker (PostgreSQL 16 e aplicação Go), aguarda a prontidão dos serviços e popula a seed de dados de forma idempotente.

- **Derrubar o ambiente:**
  ```bash
  bin/down
  ```
  Encerra imediatamente todos os containers, remove as redes e limpa os volumes, garantindo que nenhuma porta continue ocupada.

- **Rodar os Gates de Qualidade e Testes Automatizados:**
  ```bash
  bin/gates
  ```
  Executa a suíte de testes automatizados com detecção de concorrência (`-race`) e verificações estáticas.

- **Executar a Seed Manualmente:**
  ```bash
  bin/seed
  ```
  Popula o banco com os organizadores, participantes e chave de API de teste sem duplicar dados.

---

## 2. Endereços

- **Aplicação Web (`$WEB`):** `http://localhost:8080`
- **API de Parceiros (`$API`):** `http://localhost:8080`

---

## 3. Credenciais de Teste

| Usuário / Papel | Email / Identificador | Senha / Chave |
| :--- | :--- | :--- |
| **Organizador A** | `org_a@catraca.local` | `senha123` |
| **Organizador B** | `org_b@catraca.local` | `senha123` |
| **Participante** | `user@catraca.local` | `senha123` |
| **Chave de Parceiro (Header `X-Api-Key`)** | `catraca_partner_secret_key` | — |

---

## 4. Mapa dos Artefatos

- **PRD (Features, Provê/Consome, Grafo, Waves, Critérios R01–R13 e Cross-Feature, Fora de Escopo):** [`PRD.md`](PRD.md)
- **Porta de Entrada dos Agentes:** [`AGENTS.md`](AGENTS.md) (referenciado por [`CLAUDE.md`](CLAUDE.md))
- **Arquivo de Estado do Projeto:** [`project-state.json`](project-state.json)
- **Pastas de Cada Feature (Spec, Plano, Contrato e Relatórios Imutáveis):**
  - **F01 (Event Core & Organizer Access):** [`features/f01-event-core/`](features/f01-event-core/)
  - **F02 (Storefront & Buyer Area):** [`features/f02-storefront/`](features/f02-storefront/)
  - **F03 (Partner API):** [`features/f03-partner-api/`](features/f03-partner-api/)
  - **F04 (Payment Gateway & Concurrency Control):** [`features/f04-payment-gateway/`](features/f04-payment-gateway/)
  - **F05 (Operations, Check-in & Cancellation Cascade):** [`features/f05-operations/`](features/f05-operations/)
- **Especificações Principais (OpenSpec Main Specs):** [`openspec/specs/`](openspec/specs/)
  - `event-management`: [`openspec/specs/event-management/spec.md`](openspec/specs/event-management/spec.md)
  - `storefront`: [`openspec/specs/storefront/spec.md`](openspec/specs/storefront/spec.md)
  - `partner-api`: [`openspec/specs/partner-api/spec.md`](openspec/specs/partner-api/spec.md)
  - `payment-gateway`: [`openspec/specs/payment-gateway/spec.md`](openspec/specs/payment-gateway/spec.md)
  - `event-operations`: [`openspec/specs/event-operations/spec.md`](openspec/specs/event-operations/spec.md)
- **Artefatos OpenSpec Arquivados:** [`openspec/changes/archive/2026-11-26-init-catraca-mvp/`](openspec/changes/archive/2026-11-26-init-catraca-mvp/)
  - Proposta: [`openspec/changes/archive/2026-11-26-init-catraca-mvp/proposal.md`](openspec/changes/archive/2026-11-26-init-catraca-mvp/proposal.md)
  - Design Técnico: [`openspec/changes/archive/2026-11-26-init-catraca-mvp/design.md`](openspec/changes/archive/2026-11-26-init-catraca-mvp/design.md)
  - Plano de Tarefas por Waves: [`openspec/changes/archive/2026-11-26-init-catraca-mvp/tasks.md`](openspec/changes/archive/2026-11-26-init-catraca-mvp/tasks.md)

### PRs da Wave Paralela (Wave 2)
A Wave 2 foi desenvolvida simultaneamente em branches separadas com histórico de commits entrelaçados e integradas à `main` via PRs no GitHub:
- **[PR #2 (F02 - Storefront)](https://github.com/tiago-ferreira/desafio-catraca/pull/2):** Branch `feature/f02-storefront` (Commits `4792d7f` e `118161d`)
- **[PR #3 (F03 - Partner API)](https://github.com/tiago-ferreira/desafio-catraca/pull/3):** Branch `feature/f03-partner-api` (Commits `7d42aef`, `740b45d` e resolução de conflito `7efecb4`)

---

## 5. Decisões Arquiteturais

### A Stack e Por Quê
- **Go 1.27 e PostgreSQL 16 em Docker:**
  Go compila em binário nativo estático com altíssima performance e controle de concorrência via Goroutines, eliminando cold starts e dependências pesadas no host do avaliador. A interface Web utiliza Go `html/template` servida diretamente pelo mesmo binário da API REST, unificando a aplicação em um único processo leve.

### Como a Regra R07 foi Garantida sob Concorrência Máxima
- No momento da tentativa de compra, o sistema inicia uma transação com bloqueio pessimista a nível de linha no PostgreSQL:
  ```sql
  SELECT id, capacity, status, price_cents FROM events WHERE id = $1 FOR UPDATE;
  ```
  Em seguida, conta as vagas ocupadas (`pending` + `confirmed`) no mesmo snapshot serializado. Se a contagem for igual ou superior à lotação, a transação aborta imediatamente com HTTP 409 `sold_out`. Isso assegura matematicamente que em uma rajada de 30 compras simultâneas para um evento de 5 vagas, **exatamente 5 recebam HTTP 202** e **25 recebam HTTP 409**, sem overselling.

### Como a Resposta Assíncrona do Gateway foi Implementada
- Após o commit da reserva pendente (HTTP 202 respondido em milissegundos), uma Goroutine independente é despachada para simular o delay específico do cartão (`time.Sleep`).
- Ao concluir o tempo de espera, a atualização é estritamente condicional:
  ```sql
  UPDATE tickets SET status = $new_status, updated_at = NOW() WHERE id = $ticket_id AND status = 'pending';
  ```
  Se o evento foi cancelado no intervalo (passando o ingresso para `cancelled` ou `refunded` via R11), a cláusula `AND status = 'pending'` afeta 0 linhas, garantindo que o cancelamento seja irreversível e imune a callbacks atrasados (Passos 13 e 14 do avaliador).

### Como a Avaliação foi Isolada do Implementador
- Cada feature conta com um contrato formal (`contract.md`) com itens verificáveis por comandos objetivos.
- Os relatórios de avaliação foram gerados por subagentes com contexto isolado, registrando commit avaliado, evidências textuais e veredito final. Cada relatório é commitado uma única vez e permanece imutável.
