# Feature Spec: F04 - Payment Gateway & Concurrency Control

## 1. Visão Geral
Motor de controle atômico de concorrência com locks pessimistas no PostgreSQL e gateway de pagamento assíncrono com latências estritas determinadas pelos 4 últimos dígitos do cartão (R05, R06, R07, R08).

## 2. Decisões Técnicas
- **Atomicidade (R07)**: Lock transacional `SELECT id, capacity, status, price_cents FROM events WHERE id = $1 FOR UPDATE`. Garante que sob 30 requisições simultâneas em evento de 5 vagas, exatamente 5 recebam 202 e 25 recebam 409 `sold_out`.
- **Delays Simulados do Gateway**:
  - `0001`: Aprovado (`confirmed`), 2 a 5s
  - `0002`: Recusado (`declined`), 2 a 5s
  - `0003`: Aprovado (`confirmed`), 30 a 40s
  - `0004`: Recusado (`declined`), 30 a 40s
  - Qualquer outro final: Recusado (`declined`), 2 a 5s
- **Atualização Condicional (R08, R11)**:
  `UPDATE tickets SET status = $1, updated_at = NOW() WHERE id = $2 AND status = 'pending'`.
  Se o evento foi cancelado no intervalo, a linha já não está mais pendente e não é sobrescrita.
