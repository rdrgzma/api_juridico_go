#!/usr/bin/env bash
set -euo pipefail

APP_DIR="${APP_DIR:-/var/www/api_juridico_go}"
GO_BIN="${GO_BIN:-/usr/local/go/bin/go}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:8000/saude}"
UP_URL="${UP_URL:-http://127.0.0.1:8000/up}"
TARGET_REF="${1:-main}"

cd "$APP_DIR"

echo "==> [1/6] Preparando versão e commit..."
APP_VER="2.1.0"
if [ -f VERSION ]; then
  APP_VER="$(tr -d '[:space:]' < VERSION)"
fi
if [[ "$TARGET_REF" == v* ]]; then
  APP_VER="${TARGET_REF#v}"
fi
SHORT_SHA="$(git rev-parse --short HEAD)"
BUILT_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "    Versão: v${APP_VER} | Commit: ${SHORT_SHA} | Ref: ${TARGET_REF}"

echo "==> [2/6] Compilando frontend..."
if [ -f package-lock.json ]; then
  npm ci --no-audit --no-fund
else
  npm install --no-audit --no-fund
fi
npm run build

echo "==> [3/6] Compilando binário Go..."
"$GO_BIN" build -trimpath \
  -ldflags "-s -w -X app/support/buildinfo.Version=${APP_VER} -X app/support/buildinfo.Commit=${SHORT_SHA} -X app/support/buildinfo.BuiltAt=${BUILT_AT}" \
  -o robo-juridico.next .
chmod +x robo-juridico.next

echo "==> [4/6] Backup pré-migração do SQLite e execução de migrations..."
mkdir -p storage/backups
DB_PATH="storage/database.sqlite"
if [ -f "$DB_PATH" ]; then
  STAMP="$(date -u +%Y%m%d_%H%M%S)"
  cp "$DB_PATH" "storage/backups/database_${STAMP}_${SHORT_SHA}.sqlite"
  ls -1t storage/backups/database_*.sqlite 2>/dev/null | tail -n +11 | xargs -r rm -f
fi
./robo-juridico.next migrate --force

echo "==> [5/6] Troca atômica de binário e reinício dos serviços..."
if [ -f robo-juridico ]; then
  cp -f robo-juridico robo-juridico.prev
fi
mv -f robo-juridico.next robo-juridico
chown -R www-data:www-data "$APP_DIR"

systemctl restart robo-juridico robo-juridico-queue

echo "==> [6/6] Validando healthcheck (${HEALTH_URL})..."
APP_HOST=""
if [ -f .env ]; then
  APP_HOST="$(sed -n 's/^APP_URL=https\?:\/\/\([^/[:space:]]*\).*/\1/p' .env | head -n 1)"
fi

check_health() {
  if [ -n "$APP_HOST" ]; then
    curl -fsS -H "Host: ${APP_HOST}" "$HEALTH_URL" >/dev/null 2>&1 && curl -fsS "$UP_URL" >/dev/null 2>&1
  else
    curl -fsS "$UP_URL" >/dev/null 2>&1
  fi
}

OK=0
for i in $(seq 1 15); do
  if check_health; then
    OK=1
    break
  fi
  sleep 1
done

if [ "$OK" -ne 1 ]; then
  echo "ERRO: Healthcheck falhou! Executando rollback automático para versão anterior..." >&2
  if [ -f robo-juridico.prev ]; then
    mv -f robo-juridico.prev robo-juridico
    chown www-data:www-data robo-juridico
    systemctl restart robo-juridico robo-juridico-queue
  fi
  exit 1
fi

echo "==> Deploy concluído com sucesso:"
if [ -n "$APP_HOST" ]; then
  curl -fsS -H "Host: ${APP_HOST}" "$HEALTH_URL" || true
  echo ""
fi
systemctl is-active robo-juridico robo-juridico-queue
