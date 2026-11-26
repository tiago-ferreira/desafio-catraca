# Tasks: Catraca MVP Implementation Plan

## 1. Harness & Foundation Setup (Wave 0)

- [x] 1.1 Configurar estrutura Go (go.mod, layout de pacotes) e Dockerfile para build do executável Go
- [x] 1.2 Criar docker-compose.yml com serviços `app` e `db` (PostgreSQL 16 com healthcheck) e verificar subida via container
- [x] 1.3 Criar scripts operacionais executáveis `bin/up`, `bin/down`, `bin/gates` e `bin/seed` e verificar encerramento completo no `bin/down`
- [x] 1.4 Implementar `bin/seed` idempotente criando os organizadores A e B, participante de teste e chave de API de parceiro
- [x] 1.5 Criar `AGENTS.md` na raiz com os comandos de subir, derrubar, gates e mapa de artefatos do projeto

## 2. Event Management & Multi-tenant Access (Wave 1: F01)

- [ ] 2.1 Criar esquema de banco de dados para `users` e `events` com migrations automáticas
- [ ] 2.2 Implementar autenticação baseada em sessão para organizadores e participantes
- [ ] 2.3 Implementar criação e edição de eventos validando data futura (R01), preço > 0 e lotação mínima
- [ ] 2.4 Implementar ciclo de vida (rascunho/publicado) e validação de não redução de lotação abaixo das vagas ocupadas (R02, R03)
- [ ] 2.5 Implementar isolamento multi-tenant garantindo que organizadores não acessem dados de eventos de outros (R13, R04) e verificar com testes unitários

## 3. Storefront & Buyer Area (Wave 2: F02 - Paralela)

- [ ] 3.1 Implementar vitrine pública web exibindo apenas eventos publicados e não cancelados com vagas disponíveis (R02, R05)
- [ ] 3.2 Implementar cadastro e login web para participantes
- [ ] 3.3 Implementar fluxo web de compra de ingresso gerando ingresso pendente com bloqueio imediato de vaga (R06, R07)
- [ ] 3.4 Implementar tela "Meus Ingressos" listando nome do evento, status e código único para check-in (R09) e verificar via testes de integração

## 4. Partner API Implementation (Wave 2: F03 - Paralela)

- [ ] 4.1 Criar middleware de autenticação via cabeçalho `X-Api-Key` retornando HTTP 401 para chave ausente ou inválida
- [ ] 4.2 Implementar rota `GET /api/partner/events` com serialização JSON estrita e cálculo de `availableSeats` (R05)
- [ ] 4.3 Implementar rota `POST /api/partner/events/{eventId}/purchases` com validações sequenciais (422, 404, 409, 202)
- [ ] 4.4 Implementar rota `GET /api/partner/tickets/{ticketId}` retornando detalhes do ingresso ou 404
- [ ] 4.5 Escrever suíte de testes de contrato da API de parceiros e verificar conformidade com curl/testes automatizados

## 5. Payment Gateway Engine & Concurrency Control (Wave 3: F04)

- [ ] 5.1 Implementar reserva atômica de ingressos com `SELECT ... FOR UPDATE` no PostgreSQL serializando requisições simultâneas
- [ ] 5.2 Implementar teste de concorrência com 30 requisições simultâneas para 5 vagas e verificar exatamente 5 respostas 202 e 25 respostas 409 (R07)
- [ ] 5.3 Implementar motor assíncrono de gateway simulado com latências estritas por final de cartão (0001, 0002, 0003, 0004 e outros)
- [ ] 5.4 Garantir que transições de pagamento ocorram em background sem travar a resposta HTTP inicial

## 6. Operations, Check-in & Cancellation Cascade (Wave 4: F05)

- [ ] 6.1 Implementar fluxo de check-in na página de gestão com validação estrita da ordem de precedência (R10)
- [ ] 6.2 Implementar cancelamento irreversível de evento atualizando ingressos pendentes para `cancelled` e confirmados para `refunded` em até 10s (R11)
- [ ] 6.3 Garantir que respostas tardias do gateway após cancelamento não alterem ingressos cancelados/estornados (R11) e verificar com teste automatizado
- [ ] 6.4 Implementar painel de gestão com contadores exatos e receita baseada no preço histórico de cada compra (R12, R03)

## 7. Independent Evaluation, State & Final Verification (Wave 5)

- [ ] 7.1 Configurar arquivo de rastreamento de estado do projeto listando status e relatórios de avaliação de cada feature
- [ ] 7.2 Executar avaliação independente de cada feature gerando relatórios imutáveis com evidências de comandos
- [ ] 7.3 Executar o roteiro completo de 18 passos do Fluxo do Avaliador em clone limpo e verificar aprovação integral
- [ ] 7.4 Documentar README.md completo com instruções de execução, credenciais da seed, links de PRs e decisões de arquitetura
