# Proposal: Catraca MVP Architecture & Core Specifications

## Why

O produto Catraca necessita de um MVP robusto para venda de ingressos de pequenos eventos, capaz de operar de forma confiável sob alta concorrência de compras (prevenindo overbooking) e garantindo integridade transacional entre o ciclo de vida do evento, o gateway de pagamento assíncrono e a operação de check-in. Uma tentativa anterior falhou exatamente nas interfaces entre subsistemas (concorrência descontrolada, eventos cancelados aceitando check-in e estornos computados como receita). Este projeto estabelece a especificação formal orientada por especificações (Spec-Driven Development - SDD) com contratos claros, arquitetura em Go + PostgreSQL + Docker e desenvolvimento em waves paralelas avaliadas de forma independente.

## What Changes

- **Arquitetura Base e Harness**: Criação da infraestrutura em Go, PostgreSQL e Docker, incluindo scripts operacionais (`bin/up`, `bin/down`, `bin/gates`, `bin/seed`) e documentação de entrada para agentes (`AGENTS.md`).
- **Gerenciamento de Eventos e Autenticação (F01)**: Criação, edição, publicação e isolamento multi-tenant de eventos com validação estrita de datas futuras e lotação mínima baseada em vagas ocupadas (R01, R02, R03, R04, R13).
- **Vitrine e Conta de Participante (F02)**: Interface pública de listagem de eventos disponíveis, cadastro/login de participante, checkout direto e visualização em "Meus Ingressos" (R02, R05, R06, R07, R09).
- **API de Parceiros (F03)**: Endpoints REST contratuais (`GET /api/partner/events`, `POST /api/partner/events/{eventId}/purchases`, `GET /api/partner/tickets/{ticketId}`) autenticados por cabeçalho `X-Api-Key` com tratamento estrito de códigos de retorno HTTP (R02, R05, R06, R07, R08, R09).
- **Simulação de Gateway e Controle de Concorrência (F04)**: Gateway simulado assíncrono com latências por final de cartão (2-5s e 30-40s) e garantia atômica de lotação via lock transacional no banco para prevenir overselling sob 30 requisições simultâneas (R05, R06, R07, R08).
- **Operações, Check-in e Cancelamento (F05)**: Painel de gestão do organizador com métricas financeiras em tempo real, fluxo de validação sequencial de check-in e rotina atômica de cancelamento de evento com estorno/cancelamento de ingressos em até 10 segundos, imune a callbacks atrasados do gateway (R03, R10, R11, R12, R13).

## Capabilities

### New Capabilities
- `event-management`: Gerenciamento do ciclo de vida de eventos (rascunho/publicado), controle de lotação, regras de preço e isolamento multi-tenant de organizadores (R01, R02, R03, R04, R13).
- `storefront`: Vitrine web para visitantes e participantes, compra de ingressos pela web e visualização de ingressos do usuário (R02, R05, R06, R07, R09).
- `partner-api`: API REST contratual para parceiros externos com autenticação via `X-Api-Key` e contrato estrito de payloads e erros (R02, R05, R06, R07, R08, R09).
- `payment-gateway`: Processamento assíncrono de pagamentos com gateway simulado e controle atômico de concorrência e reserva de vagas (R05, R06, R07, R08).
- `event-operations`: Fluxo de check-in com validação ordenada de regras, cancelamento irreversível com cascata de status e painel gerencial de métricas (R03, R10, R11, R12, R13).

### Modified Capabilities
*(Nenhuma capacidade modificada; inicialização do sistema a partir do zero)*

## Impact

- **Tecnologias**: Go 1.22+, PostgreSQL 16, Docker e Docker Compose.
- **Harness & Scripts**: Criação dos executáveis `bin/up`, `bin/down`, `bin/gates`, `bin/seed` e documentação `AGENTS.md`.
- **APIs Externas**: Exposição da API de parceiros nas portas especificadas no README com autenticação fixa por chave.
- **Fluxo de Trabalho**: Implementação em waves com desenvolvimento paralelo na Wave 2 (F02 e F03) através de PRs no Git e relatórios de avaliação isolados por subagentes.
