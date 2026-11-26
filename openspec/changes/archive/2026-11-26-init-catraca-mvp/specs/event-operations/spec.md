# Spec Delta: Event Operations

## Purpose

Gerencia as operações de check-in com regras rigorosas de precedência, cancelamento irreversível de eventos em cascata e o painel de métricas e receita.

## ADDED Requirements

### Requirement: Validação Sequencial de Check-in
O sistema SHALL validar códigos de ingresso na página de gestão do evento aplicando a primeira condição verdadeira da lista de precedência (R10).

#### Scenario: Código inexistente ou de outro evento
- **WHEN** o organizador informa um código que não existe ou pertence a outro evento
- **THEN** o sistema exibe a mensagem `Ingresso inválido para este evento`

#### Scenario: Evento cancelado
- **WHEN** o código pertence ao evento mas o evento está cancelado
- **THEN** o sistema exibe a mensagem `Evento cancelado`

#### Scenario: Ingresso não confirmado
- **WHEN** o ingresso pertence ao evento ativo mas possui status diferente de confirmado
- **THEN** o sistema exibe a mensagem `Ingresso não confirmado`

#### Scenario: Ingresso já utilizado
- **WHEN** o ingresso confirmado já realizou check-in anteriormente
- **THEN** o sistema exibe a mensagem `Ingresso já utilizado`

#### Scenario: Entrada liberada
- **WHEN** o ingresso é válido, pertence ao evento ativo, está confirmado e ainda não foi utilizado
- **THEN** o sistema exibe a mensagem `Entrada liberada` e marca o ingresso como utilizado (`checkedIn = true`)

### Requirement: Cancelamento Irreversível de Evento
O sistema SHALL permitir o cancelamento irreversível de eventos publicados, transformando pendentes em cancelados e confirmados em estornados em até 10s (R11).

#### Scenario: Cancelamento com cascata de ingressos
- **WHEN** o organizador confirma o cancelamento de um evento publicado
- **THEN** o evento é cancelado irreversivelmente, sai da vitrine e API, e em até 10 segundos todos os ingressos confirmados passam a `refunded` e os pendentes a `cancelled`

#### Scenario: Imunidade a respostas tardias do gateway após cancelamento
- **WHEN** o gateway de pagamento conclui o processamento de um cartão após o cancelamento do evento
- **THEN** o status do ingresso cancelado ou estornado permanece inalterado e não é sobrescrito

### Requirement: Painel de Gestão e Métricas Financeiras
O sistema SHALL exibir no painel de gestão a contagem precisa de ingressos e a receita baseada no preço vigente no momento de cada compra (R12, R03).

#### Scenario: Cálculo de receita com preços históricos
- **WHEN** um evento tem compras confirmadas realizadas sob preços diferentes antes e depois de um reajuste
- **THEN** o painel computa a receita total como a soma exata dos valores pagos por cada ingresso confirmado
