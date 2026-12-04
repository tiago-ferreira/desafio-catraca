# Feature Contract: F05 - Operations, Check-in & Cancellation Cascade

## Pré-requisitos
- Ambiente ativo via `bin/up`.
- Organizadores A e B e chave de parceiro carregados via seed.

## Itens Verificáveis

| Item | Descrição | Comando / Procedimento | Efeito Observável | Critério PRD |
| :--- | :--- | :--- | :--- | :--- |
| **F05-IT01** | Check-in aplica ordem estrita de precedência R10 (vitrine e API) | No check-in de E1, submeter: ingresso confirmado da vitrine `C1` (1ª e 2ª vez), ingresso recusado `C2`, código inexistente `ZZZZZZZZ` e código válido de outro evento `C3`; em evento cancelado E3, submeter `C6` | Mensagens exatas: `Entrada liberada` (Check-ins sobe para 1), `Ingresso já utilizado`, `Ingresso não confirmado`, `Ingresso inválido para este evento` (para `ZZZZZZZZ` e `C3`) e `Evento cancelado` (para `C6`) | `F05-CA01`, `XF-07`, `XF-08` (R09, R10) |
| **F05-IT02** | Cancelamento irreversível em cascata (<= 10s) e bloqueio pós-cancelamento | Criar/publicar E3, comprar `T5` (`0003` pendente) e `T6` (`0001` confirmado); cancelar E3 antes de 30s de `T5`; verificar vitrine, API, `T5`, `T6`, edição e republicação | E3 sai da vitrine e da API; compra em E3 retorna `404 {"error":"event_not_available"}`; em <= 10s `T6` é `refunded` e `T5` é `cancelled`; página oculta edição e `POST /edit` e `POST /publish` são rejeitados | `F05-CA02`, `XF-06`, `XF-07`, `XF-08` (R11) |
| **F05-IT03** | Imunidade pós-cancelamento a resposta tardia do gateway (45s) | Passados 45s da compra de `T5` (`0003`), consultar `GET /api/partner/tickets/{T5}` e painel de E3 | `T5` permanece `cancelled`; painel de E3 exibe `Confirmados: 0`, `Pendentes: 0`, `Check-ins: 0`, `Vagas disponíveis: 0`, `Receita: R$ 0,00` e `Estornados: 1` | `F05-CA02`, `XF-09` (R08, R11, R12) |
| **F05-IT04** | Painel de gestão com contadores exatos e receita com preço histórico | Em E1, vender 2 ingressos (vitrine + API) a R$ 100,00, alterar preço para R$ 150,00 e lotação para 3, vender 1 ingresso via API e conferir painel | Painel exibe `Confirmados: 3`, `Pendentes: 0`, `Check-ins: 0` (e `1` após check-in), `Vagas disponíveis: 0`, `Receita: R$ 350,00` e `Estornados: 0` | `F05-CA03`, `XF-07`, `XF-08` (R03, R05, R12) |
| **F05-IT05** | Cross-feature F01 → F05: isolamento operacional por organizador | Como Organizador B, tentar `GET /organizer/events/{E1}`, `POST /organizer/events/{E1}/checkin` e `POST /organizer/events/{E1}/cancel` | Todas as operações negadas sem vazamento de dados e sem alteração de estado em E1 | `XF-06` (R04, R13) |

## Mapeamento PRD → Contrato
- `F05-CA01` (R10) → `F05-IT01`
- `F05-CA02` (R11) → `F05-IT02`, `F05-IT03`
- `F05-CA03` (R03, R05, R12) → `F05-IT04`
- `XF-06` (`DEP-06: F01 -> F05`) → `F05-IT02`, `F05-IT05`
- `XF-07` (`DEP-07: F02 -> F05`) → `F05-IT01`, `F05-IT02`, `F05-IT04`
- `XF-08` (`DEP-08: F03 -> F05`) → `F05-IT01`, `F05-IT02`, `F05-IT04`
- `XF-09` (`DEP-09: F04 -> F05`) → `F05-IT03`
