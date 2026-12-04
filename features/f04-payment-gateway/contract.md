# Feature Contract: F04 - Payment Gateway & Concurrency Control

## Pré-requisitos
- Ambiente ativo via `bin/up` (modo padrão sem `GATEWAY_FAST_MODE` e sem chave de pagamento real).
- PostgreSQL ativo suportando locks transacionais `SELECT ... FOR UPDATE`.

## Itens Verificáveis

| Item | Descrição | Comando / Procedimento | Efeito Observável | Critério PRD |
| :--- | :--- | :--- | :--- | :--- |
| **F04-IT01** | Concorrência atômica sob 30 compras simultâneas (2 rodadas) | Criar e publicar 2 eventos novos (lotação 5 cada) e disparar `seq 30 \| xargs -P 30` contra `POST /api/partner/events/{id}/purchases` em cada um | Em ambas as rodadas: exatamente `5` respostas `202` e `25` respostas `409`; após até 10s, painel mostra `Confirmados: 5` e `Vagas disponíveis: 0` | `F04-CA01`, `XF-05` (R05, R07) |
| **F04-IT02** | Cross-feature F01 → F04: congelamento de preço e restrição de lotação | Comprar ingresso sob preço R$ 100,00, tentar reduzir lotação em F01 abaixo dos ocupados, aumentar lotação e mudar preço para R$ 150,00, comprar novo ingresso | Redução abaixo dos ocupados rejeitada (HTTP `400`); nova vaga imediatamente comprável e receita mantém preço histórico de cada compra | `XF-03` (R03, R05, R07) |
| **F04-IT03** | Gateway simulado: cartões rápidos (`0001`, `0002`, outros) | Executar teste unitário `TestPaymentGatewayDelaysAndOutcomes` e compra real com `4000000000000001` (vitrine e API) e `4000000000000002` | `0001` aprova em 2–5s (`confirmed`); `0002` e outros recusam em 2–5s (`declined`) liberando a vaga | `F04-CA02`, `XF-04` (R06, R08) |
| **F04-IT04** | Gateway simulado: cartões lentos (`0003`, `0004`) | Comprar via API com `4000000000000004`; verificar `pending` + vaga ocupada antes de 30s e `declined` + vaga liberada aos 45s; validar `0003` (30–40s `confirmed`) | Resposta inicial `202 pending`; antes de 30s ocupa vaga; após 45s `0004` está `declined` e libera `availableSeats` | `F04-CA02`, `XF-05` (R05, R08) |
| **F04-IT05** | Cross-feature F04 → F05: imunidade a callback tardio após cancelamento | Comprar com cartão lento `4000000000000003` em evento ativo, cancelar evento antes de 30s e consultar ingresso aos 10s e aos 45s | Ingresso muda para `cancelled` em até 10s e **permanece `cancelled`** após 45s quando o gateway conclui | `F04-CA03`, `XF-09` (R08, R11) |

## Mapeamento PRD → Contrato
- `F04-CA01` (R05, R07) → `F04-IT01`
- `F04-CA02` (R06, R08) → `F04-IT03`, `F04-IT04`
- `F04-CA03` (R08, R11) → `F04-IT05`
- `XF-03` (`DEP-03: F01 -> F04`) → `F04-IT02`
- `XF-04` (`DEP-04: F02 -> F04`) → `F04-IT03`
- `XF-05` (`DEP-05: F03 -> F04`) → `F04-IT01`, `F04-IT04`
- `XF-09` (`DEP-09: F04 -> F05`) → `F04-IT05`
