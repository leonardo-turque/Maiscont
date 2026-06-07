#!/bin/sh
set -eu

PROJECT_PATH="${VPS_PROJECT_PATH:-$(pwd)}"
ENGINE="${COMPOSE_ENGINE:-docker}"
HEALTH_URL="${DEPLOY_HEALTH_URL:-http://127.0.0.1:8088/health}"

cd "$PROJECT_PATH"

echo "== Pré-deploy =="
[ -f .env ] || { echo "ERRO: .env não existe. Crie a partir de .env.example sem commitar segredos."; exit 1; }
sh scripts/check-vps.sh
sh scripts/check-ports.sh

echo "== Atualizando código =="
if [ -d .git ]; then
  git fetch --all --prune
  git pull --ff-only
else
  echo "ERRO: pasta não é um repositório Git. Clone o projeto antes ou configure VPS_PROJECT_PATH corretamente."
  exit 1
fi

echo "== Subindo serviços sem remover volumes =="
if [ "$ENGINE" = "podman" ]; then
  podman compose -f podman-compose.yml up -d --build
  COMPOSE="podman compose -f podman-compose.yml"
else
  docker compose up -d --build
  COMPOSE="docker compose"
fi

echo "== Health check =="
ok=0
for i in $(seq 1 30); do
  if curl -fsS "$HEALTH_URL" >/dev/null 2>&1; then
    ok=1
    break
  fi
  sleep 2
done

if [ "$ok" != "1" ]; then
  echo "ERRO: health check falhou em $HEALTH_URL"
  $COMPOSE ps || true
  $COMPOSE logs --tail=200 app || true
  exit 1
fi

echo "Deploy concluído com health check OK: $HEALTH_URL"
