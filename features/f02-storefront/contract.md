# Feature Contract: F02 - Storefront & Buyer Area

## Pré-requisitos
- Ambiente ativo via `bin/up`.
- Seed carregada e capacidade de criar/publicar eventos como Organizador A.

## Itens Verificáveis

| Item | Descrição | Comando / Procedimento | Efeito Observável | Critério PRD |
| :--- | :--- | :--- | :--- | :--- |
| **F02-IT01** | Cross-feature F01 → F02: rascunho oculto e publicado visível na vitrine | Criar evento E1 em F01 sem publicar e acessar `GET /` deslogado; publicar E1 e acessar `GET /` novamente | Antes da publicação, E1 não aparece em `/`. Após publicação, E1 aparece com preço e `Vagas disponíveis` corretos | `F02-CA01`, `XF-01` (R02, R05) |
| **F02-IT02** | Evento sem vagas exibe `Ingressos esgotados` na vitrine | Esgotar as vagas de E1 e acessar `GET /` autenticado como participante | Vitrine exibe exatamente `Ingressos esgotados` e remove o formulário de compra (e `POST /events/{id}/buy` retorna `409` com `Ingressos esgotados`) | `F02-CA01` (R07) |
| **F02-IT03** | Cadastro/login/logout de participante e compra imediata como pendente | Registrar novo participante via `POST /register`, efetuar `POST /events/{id}/buy` com cartão `4000000000000001` e verificar resposta imediata | Resposta imediata (sem aguardar gateway) redireciona para `/my-tickets` exibindo ingresso com status `pendente`, ocupando vaga imediatamente | `F02-CA02` (R06) |
| **F02-IT04** | "Meus ingressos" exibe evento, status e código único | Acessar `GET /my-tickets` autenticado como participante que comprou ingresso | Página HTTP `200` lista nome do evento, rótulo de status em português e código único de 8 caracteres em `<code>` | `F02-CA03` (R09) |
| **F02-IT05** | Cross-feature F02 → F04: confirmação assíncrona na vitrine em até 5s | Aguardar até 5 segundos após a compra com cartão `4000000000000001` e recarregar `GET /my-tickets` | Status do ingresso em "Meus ingressos" muda de `pendente` para `confirmado` mantendo o mesmo código | `XF-04` (R06, R08, R09) |

## Mapeamento PRD → Contrato
- `F02-CA01` (R02, R05, R07) → `F02-IT01`, `F02-IT02`
- `F02-CA02` (R06) → `F02-IT03`
- `F02-CA03` (R09) → `F02-IT04`
- `XF-01` (`DEP-01: F01 -> F02`) → `F02-IT01`
- `XF-04` (`DEP-04: F02 -> F04`) → `F02-IT05`
