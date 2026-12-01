# Feature Spec: F01 - Event Core & Organizer Access

## 1. Visão Geral
Gerenciamento de eventos pelo organizador, ciclo de vida (rascunho/publicado), controle de datas futuras e capacidade mínima, além de isolamento multi-tenant estrito (R01, R02, R03, R04, R13).

## 2. Decisões Técnicas
- **Entidades**: Tabela `events` associada a `users(id)` via `organizer_id`.
- **Validação de Data**: Data de início precisa estar no futuro (`starts_at > NOW()`). Rejeição imediata se no passado.
- **Ciclo de Vida**: Evento nasce como `draft`. Somente evento `published` fica visível para compra.
- **Isolamento**: Verificação rigorosa de sessão de organizador. Acesso a eventos de outro organizador resulta em 403 Forbidden sem vazamento de dados.
- **Lotação**: Alterações de lotação checam contagem atual de ocupados (`pending + confirmed`). Se `nova_lotacao < ocupados`, rejeita.

## 3. Interfaces
- `GET /organizer/login` / `POST /organizer/login`
- `GET /organizer/events`
- `GET /organizer/events/new` / `POST /organizer/events/new`
- `GET /organizer/events/{id}`
- `POST /organizer/events/{id}/publish`
- `POST /organizer/events/{id}/edit`
