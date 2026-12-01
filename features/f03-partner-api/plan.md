# Feature Plan: F03 - Partner API

## Etapas de Implementação
1. Criação do modelo e tabela `api_keys`.
2. Implementação do `PartnerService` com métodos de listagem de eventos com `availableSeats`, compra com validações encadeadas e consulta de ingresso.
3. Criação do `PartnerHandler` implementando o middleware de autenticação `X-Api-Key` e serialização JSON idêntica ao brief.
4. Testes automatizados cobrindo autenticação, códigos de erro e payloads.
