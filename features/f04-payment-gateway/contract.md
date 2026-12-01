# Feature Contract: F04 - Payment Gateway & Concurrency Control

## Pré-requisitos
- PostgreSQL ativo com suporte a locks transacionais.
- Rota de compras (vitrine ou API) conectada ao `PaymentGateway`.

## Itens Verificáveis

| Item | Descrição | Comando / Procedimento | Efeito Observável | Critério PRD |
| :--- | :--- | :--- | :--- | :--- |
| **F04-IT01** | Concorrência máxima sob 30 requisições simultâneas | Disparar 30 requisições concorrentes de compra para evento com 5 vagas | Exatamente 5 requisições 202 e 25 requisições 409 `sold_out` | R07 |
| **F04-IT02** | Cartão 0001 aprova em 2 a 5s | Compra com cartão terminado em `0001` | Status muda para `confirmed` em 2-5 segundos | R08 |
| **F04-IT03** | Cartão 0002 recusa em 2 a 5s e libera vaga | Compra com cartão terminado em `0002` | Status muda para `declined` e `availableSeats` aumenta | R05, R08 |
| **F04-IT04** | Cartão 0003 aprova em 30 a 40s | Compra com cartão terminado em `0003` | Permanece `pending` até completar 30s e confirma | R08 |
| **F04-IT05** | Cartão 0004 recusa em 30 a 40s e libera vaga | Compra com cartão terminado em `0004` | Permanece `pending` até 30s, recusa e libera vaga aos 45s | R05, R08 |
| **F04-IT06** | Critério Cross-Feature F04 -> F05 | Se o evento é cancelado enquanto o gateway processa, o status cancelado não é sobrescrito | Ao completar o delay, o status continua `cancelled` ou `refunded` | Cross-Feature F04/F05, R11 |
