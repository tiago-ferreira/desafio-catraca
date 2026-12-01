# Feature Contract: F05 - Operations, Check-in & Cancellation Cascade

## Pré-requisitos
- Ambiente ativo via `bin/up`.
- Evento existente com ingressos gerados.

## Itens Verificáveis

| Item | Descrição | Comando / Procedimento | Efeito Observável | Critério PRD |
| :--- | :--- | :--- | :--- | :--- |
| **F05-IT01** | Check-in valida ordem exata de R10 | Submeter código inexistente, evento cancelado, pendente, utilizado, e válido | Mensagens textuais exatas de 1 a 5 | R10 |
| **F05-IT02** | Cancelamento irreversível atualiza ingressos em <=10s | Cancelar evento publicado com confirmados e pendentes | Confirmados viram `refunded` e pendentes `cancelled` | R11 |
| **F05-IT03** | Evento cancelado não permite novas vendas | Tentar comprar ingresso de evento cancelado | Vitrine oculta e API responde 404 `event_not_available` | R11 |
| **F05-IT04** | Painel calcula receita com preços históricos | Conferir painel após compra de ingressos com preços diferentes | Receita reflete a soma exata dos valores pagos no momento da compra | R03, R12 |
| **F05-IT05** | Critério Cross-Feature F01 -> F05 | Gestão de eventos de F01 é estendida com ações operacionais | Painel e check-in isolados por organizador | Cross-Feature F01/F05, R13 |
