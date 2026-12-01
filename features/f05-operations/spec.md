# Feature Spec: F05 - Operations, Check-in & Cancellation Cascade

## 1. Visão Geral
Rotina de check-in com precedência estrita, cancelamento irreversível de evento com cascata de estorno/cancelamento de ingressos em menos de 10s e painel gerencial de métricas e receita com preços históricos (R03, R10, R11, R12, R13).

## 2. Decisões Técnicas
- **Precedência do Check-in (R10)**:
  1. Código inexistente ou outro evento: `Ingresso inválido para este evento`
  2. Evento cancelado: `Evento cancelado`
  3. Ingresso não confirmado: `Ingresso não confirmado`
  4. Ingresso já utilizado: `Ingresso já utilizado`
  5. Entrada liberada: `Entrada liberada` (e marca `checked_in = true`)
- **Cancelamento Irreversível (R11)**:
  - Transação única atômica: evento muda para `cancelled`.
  - Ingressos `confirmed` viram `refunded`.
  - Ingressos `pending` viram `cancelled`.
- **Painel de Métricas (R12)**:
  - Confirmados (inclusive com check-in)
  - Pendentes
  - Check-ins
  - Vagas disponíveis (R05)
  - Receita (soma do valor histórico pago por confirmados)
  - Estornados
