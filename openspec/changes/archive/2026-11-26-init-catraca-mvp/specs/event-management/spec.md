# Spec Delta: Event Management

## Purpose

Permite o cadastro, edição, publicação e isolamento multi-tenant de eventos com validação estrita de datas futuras e controle de capacidade mínima.

## ADDED Requirements

### Requirement: Criação e Edição de Eventos com Data Futura
O sistema SHALL exigir nome, data e hora de início no futuro, local, lotação mínima de 1 e preço em reais maior que zero ao criar ou editar um evento (R01).

#### Scenario: Rejeição de data de início no passado
- **WHEN** o organizador submete a criação ou edição de um evento com data e hora anterior ao momento presente
- **THEN** o sistema rejeita a operação com erro de validação

#### Scenario: Criação de evento válido
- **WHEN** o organizador envia dados válidos com data futura, lotação maior ou igual a 1 e preço maior que zero
- **THEN** o evento é criado com status rascunho (`draft`)

### Requirement: Ciclo de Vida e Visibilidade de Eventos
O sistema SHALL iniciar todo evento como rascunho e permitir publicação, garantindo que apenas eventos publicados e não cancelados fiquem visíveis para venda (R02).

#### Scenario: Evento rascunho oculto da vitrine e API
- **WHEN** um evento é criado e permanece como rascunho
- **THEN** ele não é exibido na vitrine pública nem na listagem da API de parceiros

#### Scenario: Evento publicado exibido para venda
- **WHEN** o organizador publica um evento rascunho
- **THEN** o evento passa a ser exibido na vitrine e na listagem da API de parceiros com vagas disponíveis

### Requirement: Restrição de Redução de Lotação
O sistema SHALL impedir que a lotação de um evento seja alterada para um valor inferior ao total de vagas ocupadas (ingressos pendentes e confirmados) (R03).

#### Scenario: Rejeição de redução abaixo de vagas ocupadas
- **WHEN** o organizador tenta reduzir a lotação de um evento para um número menor que as vagas ocupadas atuais
- **THEN** o sistema rejeita a alteração e mantém a lotação anterior

#### Scenario: Aumento de lotação permitido
- **WHEN** o organizador aumenta a lotação ou define um valor maior ou igual às vagas ocupadas
- **THEN** o sistema atualiza a lotação com sucesso

### Requirement: Isolamento Multi-tenant do Organizador
O sistema SHALL restringir a visualização e operação de eventos para que cada organizador acesse apenas os seus próprios eventos (R13, R04).

#### Scenario: Tentativa de acesso a evento de outro organizador
- **WHEN** um organizador autenticado tenta listar ou acessar via URL direta a página de gestão de um evento pertencente a outro organizador
- **THEN** o sistema bloqueia o acesso e não exibe nenhuma informação do evento
