# Feature Plan: F04 - Payment Gateway & Concurrency Control

## Etapas de Implementação
1. Implementação da transação serializada com `SELECT ... FOR UPDATE` no `TicketService` e `PartnerService`.
2. Criação do serviço `PaymentGateway` com cálculo de latência e despacho em Goroutine.
3. Garantia de condição `WHERE status = 'pending'` na query de atualização assíncrona.
4. Testes unitários para intervalos de tempo e desfechos por número de cartão.
