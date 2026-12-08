# Changelog — Robô Jurídico

Todas as mudanças notáveis deste projeto são versionadas com Semantic Versioning (`VERSION`) e implantadas automaticamente pelo pipeline CI/CD em `.github/workflows/`.

## [2.2.0] — 2026-12-08
### Rastreabilidade, Ficha do Processo, Resiliência CNJ, Cobertura Documental e Acompanhamento
- **Rastreabilidade da consulta** (`Sprint 1`): distinção entre último movimento, última coleta bem-sucedida (`Data da coleta indisponível` para legados), horário da consulta atual, resumo de obtenção (inclusive respostas mistas), estados comprovados por fonte (`MNI`, `DataJud`, `DJEN`) e selo `Atualização agendada` somente após confirmação na fila.
- **Ficha do Processo compartilhada** (`Sprint 2`): componente único `FichaProcesso.tsx` para `/portal/web/processos` e `/portal/processos/{id}` com agrupamento por dia, filtros locais, origem de partes cadastradas pelo escritório, supressão de `— × —` e explicações locais revisáveis (`Conclusão para despacho` vs `Despacho proferido`, `Expedição de documento`, `Decurso de prazo`).
- **Resiliência da fila CNJ & snapshots** (`Sprint 3`): métricas agregadas no Admin (`execucoes_fila_cnj`), proteção contra gravações fora de ordem e downgrades parciais, `singleflight` MNI isolado por escritório/credencial, teto de execução abaixo da trava do scheduler e respeito a `Retry-After`.
- **Cobertura documental e piloto TJRS** (`Sprint 4`): seções `Decisões do processo` e `Outros documentos` (GED + peças confirmadas), vínculo apenas por identificador oficial/referência explícita (removida aproximação por 72h), diferenciação de ações (`Abrir documento`, `Ver publicação`, `Abrir processo no tribunal`), autorização estrita no download GED e ação **Enviar para o GED** (`POST /portal/ged/importar-url`) para importar peças externas da consulta diretamente para o GED e para a carteira do escritório.
- **Acompanhamento, Situação e Prazos** (`Sprint 5`): botões `Acompanhar processo` / `Parar de acompanhar` com marco inicial (`acompanhado_desde_em`), governança por plano e override individual pelo Admin (`inclui_acompanhamento` / `acompanhamento_habilitado`), deduplicação estável de novidades/alertas por e-mail, bloco `Situação do processo` ligado ao evento e pré-preenchimento do calculador de prazos (`/portal/web/prazos`) com confirmação explícita antes de criar compromisso na Agenda. *(Integração WhatsApp documentada como dependência externa futura).*

## [2.1.1] — 2026-12-06
### Correções de Planos, Limites e Perfis de Acesso
- `handlers/admin/planos/planos.go` e `Admin/Planos.tsx`: ao marcar "Aplicar aos clientes atuais deste plano", o perfil padrão (`Web` / `API` / `Web + API`) passa a ser sincronizado junto com preço, cotas e recursos (`aplicar_perfil_aos_clientes`).
- `Admin/Clientes.tsx`: trocar de plano ao editar cliente (ou clicar em `↺ Puxar perfil, limites e recursos deste plano`) agora preenche automaticamente perfil, cotas, rate limit e módulos do plano. Transferências de plano já trazem `sincPerfil` habilitado por padrão.
- `juridico/apikey/apikey.go`: chave do rate limiter em memória agora inclui o `rpm` do cliente para aplicar alterações de `limite_por_minuto` imediatamente.
- `actions/crm.go`: conversão de leads para cliente passa a herdar todos os 7 módulos do plano selecionado (`Calculadora`, `Cadastros Jurídicos`, `GED`, `Agenda`, `Equipe`, `Faturamento`, `Relatórios`).
- `actions/relatorios.go`: cota mensal `0` com relatórios habilitados passa a bloquear corretamente ao invés de liberar ilimitado.
- `handlers/admin/clientes/clientes.go`: desativar cliente passa a sincronizar `users.ativo` na mesma hora; `Portal/Dashboard.tsx` lê flags unificadas de `portalCliente`.

## [2.1.0] — 2026-12-06
### Otimizações de Consulta e Banco
- Reutilização persistente de conexões TCP/TLS para chamadas diretas e via proxy (`ProxyPool` / `ClienteHTTP`).
- Orquestração concorrente real entre DataJud e DJEN/Comunica sem bloqueio sequencial em caso de lentidão do DJEN, com backoff e aquecimento em background.
- Cache consolidado de resposta de processo (`consulta:<modo>:<pubs>:<digitos>`) com invalidação em sincronização manual (`InvalidarCacheProcesso`).
- Índices compostos no SQLite (`2026_12_06_000026_add_performance_indexes`) e sincronização enxuta de movimentações em `actions.SincronizarMovimentacoesEmProcExistente`.

### Engenharia, Versionamento e CI/CD
- Pacote `app/support/buildinfo` + arquivo `VERSION` injetados via `-ldflags` na compilação e expostos em `/saude` e nos layouts Admin/Portal.
- Workflows `.github/workflows/ci.yml` e `.github/workflows/deploy.yml` (testes Go, `go vet`, typecheck TypeScript, Vite build, GitHub Releases por tag `v*.*.*`, deploy automatizado na VPS com backup SQLite pré-migração e rollback automático em falha de healthcheck).
- Script idempotente `scripts/deploy.sh` para implantação segura com rollback instantâneo.

## [2.0.0] — 2026-12-06
- Vínculo de cálculos e laudos aos processos, inclusão opcional nos relatórios PDF/JSON e atualização de movimentações pelas consultas.
- Calculadora integrada ao painel, gestão de faturas autoatendimento, fuso horário do Admin, modais em abas, GED, cadastros PF/PJ e agenda.
