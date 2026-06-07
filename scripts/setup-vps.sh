#!/bin/sh
set -eu

PROJECT_PATH="${VPS_PROJECT_PATH:-/opt/maiscont}"
ENGINE="${COMPOSE_ENGINE:-docker}"

echo "Este script prepara dependências sem apagar dados existentes."
echo "Pasta do projeto: $PROJECT_PATH"
echo "Engine preferida: $ENGINE"

if [ "$(id -u)" -ne 0 ]; then
  echo "Execute como root ou com sudo para instalar pacotes."
  exit 1
fi

if command -v apt-get >/dev/null 2>&1; then
  apt-get update
  apt-get install -y git curl ca-certificates lsof poppler-utils
  if [ "$ENGINE" = "podman" ]; then
    apt-get install -y podman podman-compose || true
  else
    if ! command -v docker >/dev/null 2>&1; then
      apt-get install -y docker.io docker-compose-plugin || apt-get install -y docker-compose
    fi
  fi
elif command -v dnf >/dev/null 2>&1; then
  dnf install -y git curl ca-certificates lsof poppler-utils
  if [ "$ENGINE" = "podman" ]; then
    dnf install -y podman podman-compose || true
  else
    dnf install -y docker docker-compose-plugin || true
    systemctl enable --now docker || true
  fi
else
  echo "Gerenciador de pacotes não reconhecido. Instale git, curl, lsof, poppler-utils e $ENGINE manualmente."
fi

mkdir -p "$PROJECT_PATH"
echo "Pasta criada/preservada: $PROJECT_PATH"
sh "$(dirname "$0")/check-vps.sh" || true

cat <<'MSG'

Próximos passos manuais:
1. Configure acesso SSH por chave.
2. Clone o repositório na pasta do projeto ou deixe o deploy fazer isso.
3. Crie .env a partir de .env.example e ajuste senhas/domínio.
4. Configure proxy reverso para 127.0.0.1:8088.
5. Execute scripts/check-ports.sh antes do primeiro deploy.
MSG
