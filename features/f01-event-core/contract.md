# Feature Contract: F01 - Event Core & Organizer Access

## Pré-requisitos
- Ambiente ativo via `bin/up`.
- Seed carregada com organizadores A (`org_a@catraca.local`) e B (`org_b@catraca.local`).

## Itens Verificáveis

| Item | Descrição | Comando / Procedimento | Efeito Observável | Critério PRD |
| :--- | :--- | :--- | :--- | :--- |
| **F01-IT01** | Data no passado é rejeitada | Submeter criação de evento com data anterior ao momento atual | Resposta 400 com erro de validação de data futura | R01 |
| **F01-IT02** | Evento nasce como rascunho e não aparece na vitrine | Criar evento E1 sem publicar e consultar `/` e `/api/partner/events` | E1 não consta em nenhuma listagem | R02 |
| **F01-IT03** | Publicação torna evento visível | Publicar evento E1 e consultar vitrine e API | E1 aparece com status published e vagas disponíveis | R02 |
| **F01-IT04** | Redução de lotação abaixo de ocupados é bloqueada | Tentar alterar capacidade para valor menor que ingressos ocupados | Operação rejeitada com erro 400 | R03 |
| **F01-IT05** | Isolamento multi-tenant entre organizadores | Organizador B acessa URL direta de gestão do evento E1 do Organizador A | Resposta 403 Forbidden sem exibição de dados de E1 | R13, R04 |
