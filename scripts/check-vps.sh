#!/bin/sh
set -eu

PROJECT_PATH="${VPS_PROJECT_PATH:-$(pwd)}"

section() {
  printf '\n== %s ==\n' "$1"
}

section "Sistema"
uname -a || true
if [ -f /etc/os-release ]; then cat /etc/os-release; fi
echo "Usuário: $(id)"

section "Ferramentas"
for cmd in git docker podman curl ssh ss lsof ufw nft iptables nginx caddy apache2; do
  if command -v "$cmd" >/dev/null 2>&1; then
    echo "OK: $cmd -> $(command -v "$cmd")"
  else
    echo "AUSENTE: $cmd"
  fi
done
if command -v docker >/dev/null 2>&1; then docker compose version || true; fi
if command -v podman >/dev/null 2>&1; then podman compose version || true; fi

section "Recursos"
df -h "$PROJECT_PATH" 2>/dev/null || df -h .
free -h 2>/dev/null || true
uptime || true

section "Firewall"
if command -v ufw >/dev/null 2>&1; then ufw status verbose || true; fi
if command -v nft >/dev/null 2>&1; then nft list ruleset 2>/dev/null | sed -n '1,120p' || true; fi
if command -v iptables >/dev/null 2>&1; then iptables -S 2>/dev/null | sed -n '1,120p' || true; fi

section "Projeto"
echo "Pasta esperada: $PROJECT_PATH"
[ -d "$PROJECT_PATH" ] && echo "OK: pasta existe" || echo "AUSENTE: pasta não existe"
[ -f "$PROJECT_PATH/.env" ] && echo "OK: .env existe" || echo "AUSENTE: .env não existe"

section "Volumes do projeto"
if command -v docker >/dev/null 2>&1; then docker volume ls | grep -i maiscont || true; fi
if command -v podman >/dev/null 2>&1; then podman volume ls | grep -i maiscont || true; fi

section "Proxy reverso detectado"
for svc in nginx caddy apache2 npm traefik; do
  if systemctl list-units --type=service --all 2>/dev/null | grep -qi "$svc"; then
    systemctl status "$svc" --no-pager 2>/dev/null | sed -n '1,12p' || true
  fi
done

section "Portas"
sh "$(dirname "$0")/check-ports.sh"
