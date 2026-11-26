# Design: Catraca MVP Architecture

## Context

Consulte `proposal.md` para a motivação de negócio e as regras do brief. O sistema requer garantia absoluta de consistência sob concorrência (30 requisições simultâneas em 5 vagas resultando em exatamente 5 aceites e 25 rejeições), gateway simulado assíncrono com latências de até 40s, isolamento de organizadores e entrega por agentes em waves paralelas com harness unificado.

## Goals / Non-Goals

**Goals:**
- Servir a aplicação Web e a API de Parceiros em um único binário Go conteinerizado via Docker.
- Garantir atomicidade na contagem e reserva de vagas usando PostgreSQL com locks pessimistas (`SELECT ... FOR UPDATE`).
- Simular processamento assíncrono de pagamentos em background com goroutines sem bloquear a resposta HTTP 202.
- Implementar cancelamento atômico em cascata de ingressos em menos de 10 segundos, imune a callbacks atrasados de pagamento.
- Fornecer harness completo em scripts de comando único (`bin/up`, `bin/down`, `bin/gates`, `bin/seed`) e documentação em `AGENTS.md`.

**Non-Goals:**
- Gateway de pagamento real ou conexão externa de rede.
- Interface visual sofisticada ou frameworks SPA complexos (utilizar Go `html/template`).
- Envio real de e-mails ou notificações push.
- Cadastro público de organizadores (organizadores gerados exclusivamente via seed).

## Decisions

### Decisão 1: Stack Go + PostgreSQL 16 em Docker
- **Escolha**: Backend monolítico em Go 1.22+ com banco de dados PostgreSQL 16 rodando sob Docker Compose.
- **Racional**: Go oferece concorrência nativa, tipagem estática e compilação rápida em binário único. Atende com perfeição à restrição do avaliador (máquina com Docker/Git/Node), garantindo portabilidade entre Linux e macOS sem necessidade de ferramentas adicionais no host.
- **Alternativas consideradas**: Node.js/TypeScript (boa compatibilidade mas maior overhead de dependências e cold start); Python/FastAPI (maior consumo de recursos e complexidade com GIL/concorrência).

### Decisão 2: Controle de Concorrência via `SELECT ... FOR UPDATE` (R07)
- **Escolha**: Serialização transacional na tabela de eventos durante a tentativa de compra.
- **Racional**: A query `SELECT id, capacity, status FROM events WHERE id = $1 FOR UPDATE` bloqueia a linha do evento específico até o fim da transação. As vagas ocupadas (`COUNT(status IN ('pending', 'confirmed'))`) são calculadas imediatamente após o lock. Se a capacidade foi atingida, a transação aborta com rollback e retorna HTTP 409 (`sold_out`). Isso garante matematicamente a aprovação de 5 requisições e a rejeição de 25 na rajada simultânea do passo 15 do avaliador.
- **Alternativas consideradas**: Contador atômico em Redis (adicionaria dependência operacional desnecessária); Optimistic Locking com coluna version (geraria múltiplos retries complexos e propensos a falhas de timeout na rajada).

### Decisão 3: Motor Assíncrono do Gateway com Goroutines e Verificação Condicional
- **Escolha**: Despacho de goroutines de background para simular o delay do cartão (`time.Sleep`), seguido de atualização condicional no banco:
  ```sql
  UPDATE tickets 
  SET status = $new_status, updated_at = NOW() 
  WHERE id = $ticket_id AND status = 'pending';
  ```
- **Racional**: Garante desacoplamento da resposta HTTP (que retorna HTTP 202 imediatamente). A condição `AND status = 'pending'` assegura que, se o evento foi cancelado no intervalo (passando o ingresso para `cancelled` ou `refunded` via R11), a resposta tardia do gateway não altera o registro (0 rows afetadas).
- **Alternativas consideradas**: Fila externa (RabbitMQ/SQS) - descartada por violar o princípio de simplicidade do harness local.

### Decisão 4: Modelo de Dados Relacional
- **Tabelas Principais**:
  - `users`: id, name, email, password_hash, role (`organizer`, `participant`).
  - `events`: id, organizer_id, name, starts_at, location, capacity, price_cents, status (`draft`, `published`, `cancelled`), created_at, updated_at.
  - `tickets`: id, event_id, buyer_email, price_cents (preço congelado da compra), code, status (`pending`, `confirmed`, `declined`, `cancelled`, `refunded`), checked_in (boolean), created_at, updated_at.
  - `api_keys`: key, owner_name, active.

### Decisão 5: Harness e Estrutura Operacional
- `bin/up`: Executa `docker compose up -d --build`, aguarda healthcheck do PostgreSQL e da aplicação e roda `bin/seed`.
- `bin/down`: Executa `docker compose down -v` garantindo que portas e containers sejam 100% encerrados.
- `bin/gates`: Executa testes unitários, testes de concorrência com o race detector (`go test -race ./...`) e validação de linter.
- `bin/seed`: Popula de forma idempotente (`ON CONFLICT DO NOTHING`) os organizadores A e B, o participante de teste e a chave de API de parceiro.

## Risks / Trade-offs

- **[Atraso de inicialização do PostgreSQL no Docker]** → Mitigado através de `healthcheck` no Docker Compose e script no `bin/up` que aguarda ativamente a porta e conexão antes de prosseguir com a seed.
- **[Corrida entre cancelamento de evento e processamento do gateway]** → Mitigado com transação no cancelamento que altera todos os ingressos em bloco e query de pagamento estritamente condicional a `status = 'pending'`.
- **[Conflitos de merge na Wave 2 paralela]** → Mitigado pela clara segregação de responsabilidade: F02 foca nas rotas web/views de participantes e F03 foca nas rotas `/api/partner/*` com middleware de chave, consumindo o mesmo serviço de domínio.
