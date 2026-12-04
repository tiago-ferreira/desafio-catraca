# Feature Contract: F01 - Event Core & Organizer Access

## Pré-requisitos
- Ambiente ativo via `bin/up`.
- Seed carregada com Organizador A (`org_a@catraca.local` / `senha123`), Organizador B (`org_b@catraca.local` / `senha123`) e Participante (`user@catraca.local` / `senha123`).

## Itens Verificáveis

| Item | Descrição | Comando / Procedimento | Efeito Observável | Critério PRD |
| :--- | :--- | :--- | :--- | :--- |
| **F01-IT01** | Data de início no passado é rejeitada na criação e edição | Como Organizador A, submeter `POST /organizer/events/new` e `POST /organizer/events/{id}/edit` com `startsAt` no passado (ontem); testar também lotação `< 1` e preço `<= 0` | Resposta HTTP `400` com mensagem de erro de validação; evento não é criado/alterado | `F01-CA01` (R01) |
| **F01-IT02** | Evento nasce como rascunho (`draft`) e só aparece após publicação | Como Organizador A, criar evento E1 (`POST /organizer/events/new`) sem publicar; verificar página de gestão, vitrine `GET /` e `GET /api/partner/events`; depois publicar (`POST /organizer/events/{id}/publish`) | Antes de publicar: status `draft` e ausente na vitrine/API. Após publicar: status `published` e visível para venda | `F01-CA02` (R02) |
| **F01-IT03** | Redução de lotação abaixo de ocupados é rejeitada; aumento e mudança de preço são aceitos | Com ingressos ocupando vagas no evento E1, submeter `POST /organizer/events/{id}/edit` reduzindo `capacity` abaixo dos ocupados, e depois aumentando `capacity` e alterando o preço | Redução retorna HTTP `400` mantendo lotação anterior; aumento e novo preço retornam sucesso (redirect `303` -> `200`) sem alterar preço de ingressos já emitidos | `F01-CA03` (R03, R05) |
| **F01-IT04** | Página de gestão dedicada por evento | Como Organizador A, acessar `GET /organizer/events/{id}` | HTTP `200` contendo dados do evento, painel, check-in, ações de publicação/cancelamento e formulário de edição | `F01-CA04` (R04) |
| **F01-IT05** | Isolamento multi-tenant e bloqueio de participante/visitante | Como Organizador B, acessar `GET /organizer/events` e `GET /organizer/events/{id_de_A}`; repetir acesso direto como Participante logado e como visitante deslogado | Organizador B não vê E1 na lista e recebe `403 Forbidden` sem nenhum dado de E1 na URL direta; participante e visitante são bloqueados (`403` na URL direta e redirecionados para `/organizer/login` na listagem) sem vazar dados | `F01-CA05` (R13) |

## Mapeamento PRD → Contrato
- `F01-CA01` (R01) → `F01-IT01`
- `F01-CA02` (R02) → `F01-IT02`
- `F01-CA03` (R03, R05) → `F01-IT03`
- `F01-CA04` (R04) → `F01-IT04`
- `F01-CA05` (R13) → `F01-IT05`
