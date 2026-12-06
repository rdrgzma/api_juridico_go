# Changelog — Robô Jurídico

Todas as mudanças notáveis deste projeto são versionadas com Semantic Versioning (`VERSION`) e implantadas automaticamente pelo pipeline CI/CD em `.github/workflows/`.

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
