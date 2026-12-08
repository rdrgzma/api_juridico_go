# Robô Jurídico — Plataforma Unificada em Laravel for Go

> **Versão atual:** `v2.2.0` (veja [CHANGELOG.md](CHANGELOG.md) e [docs/CICD.md](docs/CICD.md))

Plataforma jurídica full-stack unificada construída em **Laravel for Go** (`go.laravel.com`) + **Inertia.js v3** + **React 19** + **TypeScript** + **Tailwind CSS v4** + **SQLite**.

Reúne em um único binário Go de alta performance:
- **API REST Jurídica (`/v1/*`)** com documentação Swagger restrita (`/docs` e `/openapi.json` para Admins e clientes `api` / `ambos`), rate limit dinâmico por minuto, header `X-API-Version` e cota mensal atômica;
- **Calculadora Judicial Pública & Integrada ao Painel (`/calculadora` e `/portal/calculadora`)** com emissão de **Laudo A4 certificado com QR Code**, validação pública (`/validar/{uuid}`), atualização 1-clique e vínculo direto a processos e relatórios;
- **Portal do Cliente (`/portal`)** com sidebar recolhível por grupos e isolamento entre perfis **`Somente API`**, **`Cliente Web`** (todos os recursos da API no painel visual, sem código) e **`Web + API`**;
- **Carteira de Clientes & Processos (`/portal/clientes-adv` e `/portal/processos`)** com **Ficha do Processo compartilhada** (`/portal/web/processos` e `/portal/processos/{id}`), rastreabilidade por fonte (`MNI 2.2.2`, `DataJud`, `DJEN`, `SQLite L2`, `Cache L1`), seções **Decisões do processo**, **Outros documentos** (GED + peças confirmadas), **Situação do processo**, acompanhamento por e-mail (`Acompanhar processo` / `Parar de acompanhar` com marco inicial, deduplicação estável e governança por plano/cliente via `inclui_acompanhamento` / `acompanhamento_habilitado`), comentários, cálculo de prazos com confirmação na Agenda e vínculo de cálculos;
- **Alertas Processuais & SMTP (`/portal/alertas` e `/admin/configuracoes`)**: disparo automático (consolidado com janela noturna) e manual por e-mail usando SMTP global do Admin ou SMTP próprio do cliente (AES-256-GCM). *Nota: entrega por WhatsApp (Evolution API / Meta Cloud API) depende de provedor e credenciais externas e está planejada para entrega futura*;
- **GED — Gestão Eletrônica de Documentos (`/portal/ged` e `/admin/ged`)** vinculado a clientes e processos, com arquivos globais do escritório e privados por usuário, além do botão **Enviar para o GED** (`POST /portal/ged/importar-url`) diretamente a partir de **Decisões do processo** e **Outros documentos** na consulta de processos;
- **Agenda Jurídica (`/portal/agenda`)** com audiências, prazos, integração Google Calendar & Outlook OAuth e exportação `.ics`;
- **Relatórios de Processos (`/portal/relatorios` e `/v1/relatorios/*`)** com exportação em **PDF** e **JSON**, opção de incluir memórias de cálculo vinculadas, controle de cota/periodicidade e ajuste de fuso horário pelo Admin;
- **Faturamento & Gateways (`/portal/faturas`, `/admin/financeiro`, `/admin/integracoes`)** com geração e pagamento self-service via **Asaas (PIX Copia e Cola / Boleto)** e **Stripe**;
- **Painel Administrativo (`/admin`)** com gestão de **Planos** (modais em abas e sincronização completa de perfil, limites e recursos), **Clientes/Perfis**, **Chaves API**, **CRM Kanban**, **Configurações de Data e Hora**, **Config. de Proxy** e **Auditoria**.

---

## Stack Tecnológica

- **Backend**: Go 1.27+ · `go.laravel.com` · SQLite (`storage/database.sqlite` com índices compostos)
- **Frontend**: React 19 · TypeScript · Inertia.js v3 · Tailwind CSS v4 · Vite+ (`vp`)
- **PDF & QR Code**: Geradores 100% nativos em Go puro (`support/pdf` e `support/qrcode`), sem necessidade de Chrome/Puppeteer ou CGO
- **Cálculos Financeiros**: Precisão decimal exata com `github.com/shopspring/decimal`

---

## Principais Módulos e Rotas

### 1. Público & Monitoramento de Versão
| Rota | Descrição |
| --- | --- |
| `GET /` e `/calculadora` | Calculadora Judicial Pública (liquidação, importação/exportação CSV/XLSX, auto-fill CNJ) |
| `GET /laudo/{uuid}/imprimir` | Laudo Pericial A4 pronto para impressão com QR Code de autenticidade |
| `GET /validar/{uuid}` | Verificação pública da assinatura SHA-256 do laudo |
| `GET /saude` | Check público da API com versão, commit, build e versão Go (`{"ok":true,"versao":"2.2.0",...}` + header `X-API-Version`) |
| `GET /up` | Healthcheck nativo do servidor HTTP |
| `GET /docs` e `/openapi.json` | Documentação Swagger UI e especificação OpenAPI `3.1.0` *(restrita a Admins e clientes com perfil API ou Web+API)* |
| `GET /login` | Autenticação unificada (redireciona Admin → `/admin`, Cliente Web → `/portal/web`, API/Ambos → `/portal`) |

### 2. Portal do Cliente (`/portal`)
- **`/portal`** — Meu Plano, Cota Mensal, perfil ativo e gráfico de consumo (14 dias)
- **`/portal/faturas`** — Histórico de faturas e geração/pagamento self-service via Asaas/Stripe (quando habilitado no plano/cliente)
- **`/portal/web`** — **Área Web Jurídica** (perfis `web` e `ambos`):
  - `/portal/web/processos` — Validador CNJ, existência rápida e consulta completa DataJud + DJEN (sincronizando movimentações inéditas na carteira)
  - `/portal/web/oab` — Processos e publicações/intimações DJEN por OAB/UF
  - `/portal/web/prazos` — Prazos processuais fatais (CPC/2015, CLT, dias corridos) + calendário forense
  - `/portal/web/financeiro` — Revisão de financiamentos (Price, SAC, Gauss) + séries históricas e coletores de índices
  - `/portal/web/webhooks` — Cadastro de monitoramentos push e testador HMAC-SHA256
- **`/portal/calculadora`** e **`/portal/calculos`** — Calculadora integrada, vínculo manual/automático com processos e atualização 1-clique
- **`/portal/relatorios`** — Relatórios de processos sob demanda ou periódicos (PDF e JSON), incluindo memórias de cálculo vinculadas
- **`/portal/clientes-adv`** e **`/portal/processos`** — Carteira de clientes (PF/PJ) e processos (sincronização DataJud/DJEN ou consulta rápida DataJud, histórico de cálculos/movimentações, comentários e agendamento direto)
- **`/portal/agenda`** — Agenda jurídica com eventos, prazos e sincronização Google/Outlook
- **`/portal/ged`** — Documentos do escritório e privados por usuário vinculados a clientes e processos
- **`/portal/equipe`** — Sub-contas da equipe e White-Label (cabeçalho e marca própria em PDFs/laudos)
- **`/portal/chaves`**, **`/portal/usos`** e **`/portal/documentacao`** — Gestão self-service de chaves `rj_live_*`, extrato de consumo e documentação (área API)

### 3. Painel Administrativo (`/admin`)
- **`/admin`** — Dashboard executivo (MRR, clientes ativos, consumo mensal, leads, auditoria e versão/build em execução)
- **`/admin/clientes`** — CRUD em abas de clientes, perfil (`web` / `api` / `ambos`), limites, recursos individuais e **transferência individual de plano**
- **`/admin/planos`** — CRUD em abas de planos, propagação de valores/limites/recursos/perfil para clientes existentes e **transferência em lote**
- **`/admin/leads`** — **CRM Kanban** com drag-and-drop, fluxos customizáveis, conversão em cliente (herdando todos os recursos do plano) e tokens `rj_crm_*`
- **`/admin/financeiro`** e **`/admin/integracoes`** — Faturas do SaaS e configuração dos gateways Asaas / Stripe
- **`/admin/configuracoes`** — Ajuste global de fuso horário, formato de data/hora e offset aplicado aos relatórios e laudos
- **`/admin/ged`**, **`/admin/proxy`**, **`/admin/chaves`**, **`/admin/usos`**, **`/admin/eventos`**, **`/admin/admins`** — GED administrativo, **Config. de Proxy** (DataImpulse), chaves, usos, auditoria e colaboradores

### 4. API REST (`/v1/*`)
- **API de Clientes (`X-API-Key: rj_live_...` ou `Authorization: Bearer ...`)** — todas as respostas retornam `X-API-Version` e `X-Request-ID`:
  - `GET /v1/conta` *(retorna cota, rate limit, `versao_api` e `commit`)*, `GET /v1/cnj/{numero}`, `GET /v1/processos/{numero}/existe`
  - `GET /v1/processos/{numero}`, `POST /v1/processos/consultar` *(cobrável — atualiza movimentações se o processo constar na carteira)*
  - `GET /v1/oab/{uf}/{numero}/processos`, `GET /v1/oab/{uf}/{numero}/publicacoes` *(cobrável)*
  - `GET /v1/calculos/indices`, `GET /v1/calculos/indices/{codigo}/serie`, `POST /v1/calculos/judicial`, `POST /v1/calculos/financiamento`, `POST /v1/calculos/importar-planilha`, `POST /v1/calculos/exportar-planilha`, `POST /v1/calculos/coletar`, `GET /v1/calculos/coletar/status`
  - `POST /v1/prazos/calcular`, `GET /v1/prazos/feriados`
  - `GET /v1/webhooks`, `POST /v1/webhooks`, `DELETE /v1/webhooks/{id}`, `POST /v1/webhooks/testar`
  - `POST /v1/relatorios/processos`, `GET /v1/relatorios`, `GET /v1/relatorios/{uuid}`, `GET /v1/relatorios/{uuid}/pdf`, `GET /v1/relatorios/configuracao`, `PUT /v1/relatorios/configuracao`
- **API de Automações do CRM (`X-CRM-Token: rj_crm_...`)** — para n8n, Make, Zapier, Typebot e webhooks:
  - `GET /v1/crm/leads`, `POST /v1/crm/leads`, `GET /v1/crm/leads/{id}`, `PATCH /v1/crm/leads/{id}`, `POST /v1/crm/leads/{id}/converter`, `DELETE /v1/crm/leads/{id}`, `GET /v1/crm/planos`, `GET /v1/crm/etapas`

---

## Estrutura de Pastas

```text
├── .github/workflows/ # Esteira CI/CD (ci.yml e deploy.yml com release por tag)
├── actions/           # Casos de uso (cálculos, CRM, planos, relatórios, faturamento, sync via consultas)
├── bootstrap/         # Configuração central da aplicação, middlewares e Inertia Share
├── commands/          # Comandos CLI e agendador (coletar-indices, gerar-relatorios)
├── database/          # Migrations, índices de performance, factories e seeders idempotentes
├── docs/              # Documentação operacional (CICD.md)
├── handlers/          # Controllers HTTP divididos em admin/, api/, portal/, calculadora/, laudos/, sessions/
├── juridico/          # Motor jurídico (CNJ, DataJud, DJEN/Comunica, orquestrador paralelo, proxy pool, calculadora, prazos, cache)
├── middleware/        # APIEnvelope (X-API-Version / cotas), APIKey, CRMToken e RequireAdmin
├── models/            # Modelos ORM (Cliente, PlanoConfig, ProcessoJuridico, CalculoSalvo, GedDocumento, Fatura, etc.)
├── resources/         # Frontend React + TypeScript + Tailwind v4 e templates HTML
├── routes/            # Definição de rotas web.go, api.go e bare.go
├── scripts/           # Scripts de deploy idempotente com backup SQLite e rollback automático (deploy.sh)
├── services/          # Container de serviços singleton
├── support/           # Utilitários puros em Go (buildinfo/, ged/, pdf/, qrcode/)
└── tests/feature/     # Suíte de testes automatizados ponta a ponta
```

---

## Execução Local (Desenvolvimento)

### Pré-requisitos
- **Go 1.27+**
- **Node.js 22.18+ / 24+ / 26+** e `npm`

### Opção 1 — Manual (Windows, Linux ou macOS)

```bash
# 1. Clonar o repositório
git clone https://github.com/rdrgzma/api_juridico_go.git
cd api_juridico_go

# 2. Instalar dependências
go mod download
npm install

# 3. Configurar ambiente
cp .env.example .env
# No Windows PowerShell: Copy-Item .env.example .env

# 4. Gerar APP_KEY, criar banco SQLite, rodar migrations e seed inicial
go run . key:generate
go run . migrate
go run . db:seed

# 5. Subir servidor Go (hot-reload via Air), queue worker e Vite em paralelo
npm run dev
```

A aplicação ficará disponível em `http://127.0.0.1:8000` (ou na porta definida pela variável `PORT` / `APP_URL`).

### Opção 2 — Com EnvKit (Windows/macOS com HTTPS local `.test`)
1. Aponte o projeto no EnvKit com framework `laravel-go` e comando `laravel dev`;
2. Configure `APP_URL=https://apijuridicogo.test` no `.env`;
3. Execute `go run . migrate` e `go run . db:seed`;
4. Inicie ou reinicie o dev server pelo EnvKit e acesse `https://apijuridicogo.test`.

### Credenciais padrão criadas pelo `db:seed`
| Perfil | E-mail | Senha | Acesso |
| --- | --- | --- | --- |
| **Administrador** | `admin@empresa.com.br` | `admin123` | `/admin` (e pré-visualização de `/portal` e `/portal/web`) |
| **Cliente Web + API (Pro)** | `cliente@empresa.com.br` | `cliente123` | `/portal`, `/portal/web`, `/portal/relatorios` e API |
| **Cliente Web Exclusivo (Pro)** | `web@empresa.com.br` | `web123` | Entra direto em `/portal/web` e `/portal/relatorios` |
| **Chave API Demo** | Header `X-API-Key` | `rj_live_demo_desenvolvimento_local_00000001` | Endpoints `/v1/*` |

> **Atenção em produção:** altere as senhas padrão e revogue a chave demo logo após o primeiro acesso.

---

## Deploy em VPS (Ubuntu / Debian Linux)

Como toda a aplicação compila em um **único binário Go** + assets estáticos em `public/build`, o deploy em VPS é leve, rápido e exige pouca RAM (funciona confortavelmente em VPS de 1 vCPU / 1 GB RAM).

### 1. Preparar a VPS

```bash
sudo apt update && sudo apt install -y git curl build-essential sqlite3 nginx certbot python3-certbot-nginx

# Instalar Go (ex.: 1.24+) e Node.js 22+ (ou compilar localmente/CI e copiar o binário + public/build)
```

### 2. Clonar, compilar frontend e gerar binário de produção

```bash
sudo mkdir -p /var/www/api_juridico_go
sudo chown -R $USER:$USER /var/www/api_juridico_go
cd /var/www/api_juridico_go

git clone https://github.com/rdrgzma/api_juridico_go.git .

# Build dos assets de produção (public/build)
npm ci
npm run build

# Compilar binário Go otimizado (sem símbolos de debug)
go build -ldflags="-s -w" -o robo-juridico .
```

### 3. Configurar `.env` de produção

```bash
cp .env.example .env
nano .env
```

Ajuste os campos principais:

```env
APP_NAME="Robô Jurídico"
APP_ENV=production
APP_DEBUG=false
APP_URL=https://seudominio.com.br

DATABASE_URL=sqlite:storage/database.sqlite
SESSION_DRIVER=database
CACHE_STORE=database
QUEUE_CONNECTION=database
INERTIA_SSR=false

LOG_CHANNEL=stderr
LOG_LEVEL=info

# Opcional: chaves internas para orquestração (formato nome:chave_min_32_chars)
API_CHAVES=
API_LIMITE_POR_MINUTO=60

# Opcional: Proxy Residencial DataImpulse (também configurável via painel em /admin/proxy)
# Modo rotativo porta 823 (econômico, 1 IP residencial BR por requisição):
CONSULTA_PROXIES=http://SEU_LOGIN__cr.br:SUA_SENHA@gw.dataimpulse.com:823
# Ou Modo Sticky multi-porta (10000+):
# CONSULTA_GATEWAY_HOST=gw.dataimpulse.com
# CONSULTA_GATEWAY_LOGIN=SEU_LOGIN
# CONSULTA_GATEWAY_SENHA=SUA_SENHA
# CONSULTA_GATEWAY_PAIS=br
# CONSULTA_GATEWAY_PORTA_INICIAL=10000
# CONSULTA_GATEWAY_PORTAS=8
# CONSULTA_PROXY_PARALELO=2
```

Gere a chave da aplicação e inicialize o banco SQLite:

```bash
mkdir -p storage/logs storage/framework/sessions storage/app/private storage/app/public
./robo-juridico key:generate
./robo-juridico migrate
./robo-juridico db:seed
```

### 4. Criar serviços `systemd` (App Web + Queue Worker)

#### Serviço Web — `/etc/systemd/system/robo-juridico.service`

```ini
[Unit]
Description=Robo Juridico Web & API Server
After=network.target

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory=/var/www/api_juridico_go
ExecStart=/var/www/api_juridico_go/robo-juridico serve --host 127.0.0.1 --port 8000
Restart=always
RestartSec=3
Environment=GIN_MODE=release

[Install]
WantedBy=multi-user.target
```

#### Queue Worker — `/etc/systemd/system/robo-juridico-queue.service`

```ini
[Unit]
Description=Robo Juridico Queue Worker
After=network.target robo-juridico.service

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory=/var/www/api_juridico_go
ExecStart=/var/www/api_juridico_go/robo-juridico queue:work
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Ajuste permissões e habilite os serviços:

```bash
sudo chown -R www-data:www-data /var/www/api_juridico_go
sudo systemctl daemon-reload
sudo systemctl enable --now robo-juridico robo-juridico-queue
sudo systemctl status robo-juridico
```

### 5. Configurar Scheduler via Cron (Índices diários + Relatórios automáticos)

O agendador em `commands/schedule.go` executa automaticamente:
- Coleta de índices econômicos (`06:00` diariamente);
- Geração de relatórios periódicos de processos (`Hourly()` — verifica clientes com periodicidade diária/semanal/quinzenal/mensal).

Adicione ao crontab do usuário `www-data`:

```bash
sudo crontab -u www-data -e
```

```cron
* * * * * cd /var/www/api_juridico_go && ./robo-juridico schedule:run >> /var/www/api_juridico_go/storage/logs/scheduler.log 2>&1
```

### 6. Proxy Reverso + HTTPS

#### Opção A — Nginx + Let's Encrypt (Certbot)

Crie `/etc/nginx/sites-available/robo-juridico`:

```nginx
server {
    listen 80;
    server_name seudominio.com.br;

    client_max_body_size 20M;

    location / {
        proxy_pass http://127.0.0.1:8000;
        proxy_redirect http:// https://;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 120s;
    }
}
```

Ative e emita o certificado TLS gratuito:

```bash
sudo ln -s /etc/nginx/sites-available/robo-juridico /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
sudo certbot --nginx -d seudominio.com.br
```

#### Opção B — Caddy (HTTPS automático zero-config)

```caddyfile
seudominio.com.br {
    encode zstd gzip
    reverse_proxy 127.0.0.1:8000
}
```

### 7. Rotina de Atualização na VPS & CI/CD

O repositório conta com pipeline automatizado em [`.github/workflows/ci.yml`](.github/workflows/ci.yml) e [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml), além do script idempotente [`scripts/deploy.sh`](scripts/deploy.sh) com backup pré-migração, build com `-ldflags` de versão e rollback automático se `/saude` falhar.

Para detalhes completos de secrets, tags `vX.Y.Z` e rollback, consulte [`docs/CICD.md`](docs/CICD.md). Atualização manual rápida na VPS:

```bash
cd /var/www/api_juridico_go
git fetch --tags origin && git checkout -f main && git pull origin main
bash scripts/deploy.sh main
```

### 8. Backup Seguro do SQLite em Produção

Use `.backup` do SQLite (seguro mesmo com o servidor em execução):

```bash
mkdir -p /var/backups/robo-juridico
sqlite3 /var/www/api_juridico_go/storage/database.sqlite ".backup '/var/backups/robo-juridico/db-$(date +%F-%H%M).sqlite'"
```

---

## Comandos Úteis & Testes

```bash
# Checagem estática Go e TypeScript
go vet ./...
npm run types:check

# Suíte completa de testes unitários e de integração
go test -count=1 ./actions/... ./support/... ./juridico/... ./tests/feature/...

# Build de produção do frontend e binário versionado
npm run build
go build -ldflags="-s -w -X app/support/buildinfo.Version=$(cat VERSION)" -o robo-juridico .

# Comandos CLI customizados do projeto
go run . juridico:coletar-indices     # Sincroniza índices oficiais (BCB, IBGE, Tribunais)
go run . juridico:gerar-relatorios    # Dispara geração de relatórios periódicos vencidos
go run . migrate                      # Executa migrations pendentes
go run . db:seed                      # Executa seeders idempotentes
```

---

## Licença

Licenciado sob [MIT](LICENSE.md).
