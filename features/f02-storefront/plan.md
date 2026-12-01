# Feature Plan: F02 - Storefront & Buyer Area

## Etapas de Implementação
1. Implementação do `TicketService.CreatePurchase` com lock e reserva imediata.
2. Criação do `StorefrontHandler` com rotas para vitrine pública (`/`), registro (`/register`) e login (`/login`).
3. Implementação do fluxo de compra (`POST /events/{id}/buy`) e tela "Meus Ingressos" (`/my-tickets`).
4. Testes automatizados de renderização e controle de sessão.
