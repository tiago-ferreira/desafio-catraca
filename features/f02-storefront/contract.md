# Feature Contract: F02 - Storefront & Buyer Area

## Pré-requisitos
- Ambiente ativo via `bin/up`.
- Pelo menos um evento publicado existente no banco.

## Itens Verificáveis

| Item | Descrição | Comando / Procedimento | Efeito Observável | Critério PRD |
| :--- | :--- | :--- | :--- | :--- |
| **F02-IT01** | Vitrine exibe eventos publicados | Acessar rota raiz `GET /` deslogado | Eventos publicados são listados com vagas disponíveis | R02, R05 |
| **F02-IT02** | Esgotado exibe mensagem clara | Acessar evento com 0 vagas disponíveis | Rótulo `Ingressos esgotados` visível | R07 |
| **F02-IT03** | Compra gera ingresso pendente e ocupa vaga | Participante logado compra ingresso com cartão 0001 | Ingresso criado com status `pending` ocupando vaga | R06, R08 |
| **F02-IT04** | "Meus Ingressos" exibe código e status | Acessar `/my-tickets` após compra | Ingresso listado com código único e status | R09 |
| **F02-IT05** | Critério Cross-Feature F02 -> F04 | Compra na vitrine dispara processamento assíncrono do gateway | Em até 5 segundos status atualiza para `confirmed` | Cross-Feature F02/F04 |
