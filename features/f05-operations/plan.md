# Feature Plan: F05 - Operations, Check-in & Cancellation Cascade

## Etapas de Implementação
1. Implementação do `OperationsService.CheckIn` cobrindo a ordem de precedência R10.
2. Implementação do `OperationsService.CancelEvent` com transação em cascata R11.
3. Implementação do `OperationsService.GetEventDashboard` computando métricas e receita com preços históricos R12.
4. Integração na interface do organizador (`OrganizerHandler`).
5. Testes unitários de conformidade com os critérios contratuais.
