# Feature Spec: F02 - Storefront & Buyer Area

## 1. Visão Geral
Vitrine pública para listagem de eventos ativos, cadastro e login de participantes, compra de ingressos pela web com alocação imediata de vaga e área "Meus Ingressos" (R02, R05, R06, R07, R09).

## 2. Decisões Técnicas
- **Vitrine**: Exibe somente eventos onde `status = 'published'`. Se `availableSeats == 0`, renderiza rótulo `Ingressos esgotados`.
- **Autenticação**: Cookie HTTPOnly de sessão de participante (`participant_token`).
- **Compra Web**: Cria ingresso com status `pending`, código único alfanumérico e ocupa vaga imediatamente.
- **Meus Ingressos**: Consulta por `user_id`, listando evento, status atual do ingresso e código para check-in.
