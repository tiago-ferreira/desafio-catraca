# Spec Delta: Payment Gateway

## Purpose

Gerencia o controle atômico de concorrência na reserva de ingressos e simula o processamento assíncrono de pagamento com regras de latência por cartão.

## ADDED Requirements

### Requirement: Controle Atômico de Concorrência e Lotação
O sistema SHALL processar compras de ingressos de forma atômica e serializada, garantindo que as vagas ocupadas nunca ultrapassem a lotação (R05, R07).

#### Scenario: Rajada de 30 compras simultâneas para evento com 5 vagas
- **WHEN** 30 requisições simultâneas de compra são disparadas contra um evento com 5 vagas disponíveis
- **THEN** exatamente 5 requisições recebem status HTTP 202 e exatamente 25 recebem HTTP 409 com corpo `{"error":"sold_out"}`

### Requirement: Motor de Gateway Simulado com Delays por Cartão
O sistema SHALL processar o pagamento em segundo plano aplicando latências e desfechos estritos de acordo com os 4 últimos dígitos do cartão (R08).

#### Scenario: Cartão final 0001 aprovado rapidamente
- **WHEN** uma compra é criada com cartão final `0001`
- **THEN** o gateway simula latência entre 2 e 5 segundos e atualiza o status do ingresso para `confirmed`

#### Scenario: Cartão final 0002 recusado rapidamente
- **WHEN** uma compra é criada com cartão final `0002`
- **THEN** o gateway simula latência entre 2 e 5 segundos, atualiza o status para `declined` e libera a vaga

#### Scenario: Cartão final 0003 aprovado com atraso longo
- **WHEN** uma compra é criada com cartão final `0003`
- **THEN** o gateway simula latência entre 30 e 40 segundos e atualiza o status para `confirmed`

#### Scenario: Cartão final 0004 recusado com atraso longo
- **WHEN** uma compra é criada com cartão final `0004`
- **THEN** o gateway simula latência entre 30 e 40 segundos, atualiza o status para `declined` e libera a vaga

### Requirement: Validação de Formato do Cartão
O sistema SHALL exigir que o número do cartão possua exatamente 16 dígitos numéricos antes de criar qualquer reserva (R06).

#### Scenario: Cartão com tamanho diferente de 16 dígitos
- **WHEN** a compra é tentada com cartão contendo menos ou mais de 16 dígitos
- **THEN** o sistema rejeita a operação com erro de validação antes de alocar qualquer ingresso
