#!/bin/sh
set -eu

SSH_PORT="${SSH_PORT:-22}"
APPLY="${APPLY:-0}"

echo "Modo: $([ "$APPLY" = "1" ] && echo aplicar || echo dry-run)"
echo "SSH preservado na porta $SSH_PORT."

show_state() {
  if command -v ufw >/dev/null 2>&1; then ufw status verbose || true; fi
  if command -v nft >/dev/null 2>&1; then nft list ruleset 2>/dev/null | sed -n '1,160p' || true; fi
  if command -v iptables >/dev/null 2>&1; then iptables -S 2>/dev/null | sed -n '1,160p' || true; fi
}

echo "== Estado atual =="
show_state

if ! command -v ufw >/dev/null 2>&1; then
  echo "UFW não encontrado. Consulte docs/FIREWALL_E_SEGURANCA.md para nftables/iptables."
  exit 0
fi

echo "== Plano UFW =="
echo "ufw allow ${SSH_PORT}/tcp"
echo "ufw allow 80/tcp"
echo "ufw allow 443/tcp"
echo "ufw deny 5432/tcp"
echo "ufw deny 8080/tcp"
echo "ufw deny 8088/tcp"
echo "ufw default deny incoming"
echo "ufw default allow outgoing"

if [ "$APPLY" != "1" ]; then
  echo "Nada foi alterado. Execute APPLY=1 SSH_PORT=$SSH_PORT sh scripts/setup-firewall.sh para aplicar."
  exit 0
fi

mkdir -p firewall-backups
ufw status verbose > "firewall-backups/ufw-before-$(date +%Y%m%d%H%M%S).txt" || true
ufw allow "${SSH_PORT}/tcp"
ufw allow 80/tcp
ufw allow 443/tcp
ufw deny 5432/tcp || true
ufw deny 8080/tcp || true
ufw deny 8088/tcp || true
ufw default deny incoming
ufw default allow outgoing
ufw --force enable
ufw status verbose
