# Controle de Versões e Pipeline CI/CD

Este repositório utiliza **Semantic Versioning** (`VERSION` + tags Git `vX.Y.Z`) e workflows do GitHub Actions para garantir que nenhuma alteração chegue em produção sem passar por tipagem TypeScript, build Vite, `go vet` e suíte de testes.

## Workflows configurados

1. **[`.github/workflows/ci.yml`](../.github/workflows/ci.yml)**
   - Executado em `push` para `main`, `pull_request` e tags `v*.*.*`.
   - Roda `npm run types:check`, `npm run build`, `go vet ./...`, `go test -race -count=1 ...` e valida a compilação do binário com `-ldflags`.

2. **[`.github/workflows/deploy.yml`](../.github/workflows/deploy.yml)**
   - Executado em `push` para `main`, tags `v*.*.*` ou execução manual (`workflow_dispatch`, permitindo informar qualquer tag/SHA para **rollback**).
   - Cria automaticamente um **GitHub Release** com changelog quando uma tag `v*.*.*` é enviada (`git tag v2.1.0 && git push origin v2.1.0`).
   - Conecta via SSH na VPS e executa [`scripts/deploy.sh`](../scripts/deploy.sh):
     - Faz backup do SQLite em `storage/backups/` (mantendo os 10 últimos).
     - Compila o frontend e o binário Go injetando `Version`, `Commit` e `BuiltAt` em `app/support/buildinfo`.
     - Executa `./robo-juridico.next migrate --force`.
     - Realiza troca atômica guardando `robo-juridico.prev` para rollback.
     - Valida `/saude` e `/up`; se houver falha, restaura automaticamente o binário anterior.

## Secrets necessários no GitHub (`Settings -> Secrets and variables -> Actions`)

| Secret | Descrição | Exemplo |
| --- | --- | --- |
| `VPS_HOST` | IP ou host do servidor | `216.22.27.78` |
| `VPS_USER` | Usuário SSH (opcional, padrão `root`) | `root` |
| `VPS_PASSWORD` | Senha SSH do servidor (alternativa ao `VPS_SSH_KEY`) | `********` |
| `VPS_SSH_KEY` | Chave privada SSH autorizada na VPS (opcional se `VPS_PASSWORD` estiver definido) | Conteúdo Ed25519 |
| `VPS_PORT` | Porta SSH (opcional, padrão `22`) | `22` |

## Como lançar uma nova versão

```bash
# 1. Atualize VERSION e CHANGELOG.md
git add VERSION CHANGELOG.md
git commit -m "chore(release): v2.1.0"
git tag v2.1.0
git push origin main --tags
```

## Consulta de versão em produção

- Endpoint JSON: `GET /saude` -> retorna `versao`, `commit`, `built_at` e `go_version`.
- Interface Admin & Portal: rodapé discreto da sidebar exibe `v<versao> · <commit>`.
