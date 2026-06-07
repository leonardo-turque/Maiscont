#!/bin/sh
set -eu

section() {
  printf '\n== %s ==\n' "$1"
}

ok() {
  printf 'OK: %s\n' "$1"
}

warn() {
  printf 'ATENÇÃO: %s\n' "$1"
}

section "Contexto"
echo "Diretório: $(pwd)"
echo "Usuário: $(id -un 2>/dev/null || id -u)"
echo "UID: $(id -u)"

section "Arquivos do projeto"
[ -f .env ] && ok ".env existe" || warn ".env não existe. Rode: cp .env.example .env"
[ -f docker-compose.yml ] && ok "docker-compose.yml existe" || warn "docker-compose.yml não encontrado"
[ -f podman-compose.yml ] && ok "podman-compose.yml existe" || warn "podman-compose.yml não encontrado"

section "Docker"
if command -v docker >/dev/null 2>&1; then
  echo "docker: $(docker --version 2>/dev/null || true)"
  echo "contexto atual: $(docker context show 2>/dev/null || echo desconhecido)"
  docker context ls 2>/dev/null || true
  if docker info >/tmp/maiscont-docker-info.$$ 2>/tmp/maiscont-docker-err.$$; then
    ok "Docker daemon está acessível"
    echo "Comando recomendado: docker compose up -d --build"
  else
    warn "Docker CLI existe, mas o daemon não está acessível"
    cat /tmp/maiscont-docker-err.$$ 2>/dev/null || true
    cat <<'MSG'

Se quiser usar Docker Desktop:
  systemctl --user start docker-desktop
  sleep 10
  docker context use desktop-linux
  docker info
  docker compose up -d --build

Se quiser usar Docker Engine normal:
  abra um terminal interativo e rode:
  sudo systemctl enable --now docker
  docker context use default
  docker info
  docker compose up -d --build

Se aparecer erro de permissão no Docker Engine:
  sudo usermod -aG docker $USER
  faça logout/login ou rode: newgrp docker
MSG
  fi
  rm -f /tmp/maiscont-docker-info.$$ /tmp/maiscont-docker-err.$$
else
  warn "docker não encontrado"
fi

section "Podman"
if command -v podman >/dev/null 2>&1; then
  echo "podman: $(podman --version 2>/dev/null || true)"
  if podman info >/tmp/maiscont-podman-info.$$ 2>/tmp/maiscont-podman-err.$$; then
    ok "Podman está acessível"
  else
    warn "Podman existe, mas não respondeu ao info"
    cat /tmp/maiscont-podman-err.$$ 2>/dev/null || true
  fi

  if command -v systemctl >/dev/null 2>&1; then
    if systemctl --user is-active podman.socket >/dev/null 2>&1; then
      ok "podman.socket de usuário está ativo"
    else
      warn "podman.socket de usuário não está ativo"
      echo "Para usar Docker Compose como provider do Podman:"
      echo "  systemctl --user enable --now podman.socket"
      echo "  export DOCKER_HOST=unix:///run/user/\$(id -u)/podman/podman.sock"
      echo "  podman compose -f podman-compose.yml up -d --build"
    fi
  fi

  if command -v podman-compose >/dev/null 2>&1; then
    ok "podman-compose nativo encontrado"
    echo "Comando alternativo: podman-compose -f podman-compose.yml up -d --build"
  else
    warn "podman-compose nativo não encontrado"
    echo "Se preferir Podman sem Docker Desktop, instale podman-compose pelo gerenciador da sua distro."
  fi
  rm -f /tmp/maiscont-podman-info.$$ /tmp/maiscont-podman-err.$$
else
  warn "podman não encontrado"
fi

section "Portas"
sh scripts/check-ports.sh || true

section "Resumo"
cat <<'MSG'
Escolha apenas um caminho:
1. Docker Desktop: precisa do serviço docker-desktop rodando e contexto desktop-linux.
2. Docker Engine: precisa do serviço docker rodando e contexto default.
3. Podman: precisa do podman.socket ou podman-compose nativo.

Depois que o daemon escolhido responder em "docker info" ou "podman info", suba o projeto.
MSG
