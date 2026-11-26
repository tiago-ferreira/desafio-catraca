# Spec Delta: Storefront

## Purpose

Fornece a vitrine pública de eventos, fluxo de cadastro/autenticação de participantes e área "Meus Ingressos" para acompanhamento de compras.

## ADDED Requirements

### Requirement: Vitrine Pública de Eventos
O sistema SHALL disponibilizar uma vitrine pública acessível a visitantes e participantes listando apenas eventos publicados e não cancelados com vagas disponíveis (R02, R05).

#### Scenario: Visualização de eventos disponíveis na vitrine
- **WHEN** um visitante acessa a vitrine
- **THEN** o sistema exibe apenas eventos com status publicado e não cancelados, indicando vagas disponíveis

#### Scenario: Evento esgotado na vitrine
- **WHEN** a lotação do evento é atingida e não há vagas disponíveis
- **THEN** a vitrine exibe a mensagem `Ingressos esgotados` e desabilita a compra

### Requirement: Compra de Ingresso pelo Participante
O sistema SHALL permitir que participantes autenticados comprem ingressos na vitrine, nascendo como pendentes e ocupando vaga imediatamente (R06, R07).

#### Scenario: Compra com sucesso na vitrine
- **WHEN** um participante autenticado submete a compra de um ingresso para evento com vaga disponível usando cartão válido
- **THEN** o ingresso nasce com status `pending`, ocupa uma vaga imediatamente e a resposta é concluída sem aguardar o gateway

### Requirement: Área Meus Ingressos
O sistema SHALL disponibilizar a área "Meus Ingressos" para participantes autenticados visualizarem evento, status e código de cada ingresso comprado (R09).

#### Scenario: Listagem de ingressos comprados
- **WHEN** o participante acessa "Meus Ingressos"
- **THEN** o sistema exibe todos os ingressos comprados pelo participante com nome do evento, status atualizado e código único de check-in
