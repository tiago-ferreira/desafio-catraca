# Feature Plan: F01 - Event Core & Organizer Access

## Etapas de Implementação
1. Modelagem relacional da tabela `events` e `users` no PostgreSQL.
2. Implementação do `AuthService` com hash bcrypt e sessões.
3. Implementação do `EventService` com validações de data futura, capacidade mínima e preço.
4. Implementação de rotas e templates web para organizador em `OrganizerHandler`.
5. Testes unitários para isolamento de tenant e validações de regras R01 e R03.
