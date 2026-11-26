# Spec Delta: Partner API

## Purpose

Disponibiliza a API REST estrita para parceiros externos com autenticação por chave de API no cabeçalho `X-Api-Key` e contrato rigoroso de rotas e códigos HTTP.

## ADDED Requirements

### Requirement: Autenticação via Chave de API
O sistema SHALL exigir o cabeçalho `X-Api-Key` válido em todas as rotas da API de parceiros, rejeitando requisições sem chave ou com chave incorreta com HTTP 401.

#### Scenario: Requisição sem chave de API
- **WHEN** uma requisição é enviada para qualquer rota sob `/api/partner/*` sem o cabeçalho `X-Api-Key`
- **THEN** o sistema responde com status HTTP 401 e corpo `{"error":"unauthorized"}`

#### Scenario: Requisição com chave inválida
- **WHEN** uma requisição é enviada com cabeçalho `X-Api-Key` diferente da chave configurada
- **THEN** o sistema responde com status HTTP 401 e corpo `{"error":"unauthorized"}`

### Requirement: Listagem Contratual de Eventos
O sistema SHALL fornecer o endpoint `GET /api/partner/events` retornando array JSON de eventos publicados e não cancelados com `availableSeats` e `priceCents`.

#### Scenario: Consulta de eventos disponíveis
- **WHEN** o parceiro autenticado executa `GET /api/partner/events`
- **THEN** o sistema responde HTTP 200 com array de eventos contendo `id`, `name`, `startsAt`, `priceCents` e `availableSeats`

### Requirement: Compra de Ingressos via API de Parceiros
O sistema SHALL disponibilizar o endpoint `POST /api/partner/events/{eventId}/purchases` verificando regras de validação na ordem exata definida no contrato.

#### Scenario: Dados da requisição inválidos
- **WHEN** a compra é enviada com campo faltando, e-mail malformado ou número de cartão diferente de 16 dígitos
- **THEN** o sistema responde HTTP 422 com corpo `{"error":"invalid_request"}`

#### Scenario: Evento inexistente, rascunho ou cancelado
- **WHEN** a compra válida é enviada para um `eventId` inexistente, em status rascunho ou cancelado
- **THEN** o sistema responde HTTP 404 com corpo `{"error":"event_not_available"}`

#### Scenario: Evento esgotado
- **WHEN** a compra é enviada para um evento publicado sem vagas disponíveis
- **THEN** o sistema responde HTTP 409 com corpo `{"error":"sold_out"}`

#### Scenario: Compra aceita com sucesso
- **WHEN** a compra com dados válidos é enviada para um evento publicado com vagas disponíveis
- **THEN** o sistema responde HTTP 202 com corpo contendo `ticketId`, `code`, `status` igual a `pending`

### Requirement: Consulta de Ingresso via API de Parceiros
O sistema SHALL disponibilizar o endpoint `GET /api/partner/tickets/{ticketId}` para consulta de ingressos emitidos por qualquer canal.

#### Scenario: Ingresso não encontrado
- **WHEN** o parceiro consulta um `ticketId` que não existe no sistema
- **THEN** o sistema responde HTTP 404 com corpo `{"error":"ticket_not_found"}`

#### Scenario: Ingresso localizado
- **WHEN** o parceiro consulta um `ticketId` existente
- **THEN** o sistema responde HTTP 200 com `ticketId`, `code`, `eventId`, `status` e booleano `checkedIn`
