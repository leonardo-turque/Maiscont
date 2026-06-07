#!/bin/sh
set -eu

APPLY="${APPLY:-0}"
SSH_PORT="${SSH_PORT:-22}"
TMP_FILE="$(mktemp)"
trap 'rm -f "$TMP_FILE"' EXIT

if ! command -v curl >/dev/null 2>&1 || ! command -v ufw >/dev/null 2>&1; then
  echo "Requer curl e ufw. Nada alterado."
  exit 0
fi

curl -fsS https://www.cloudflare.com/ips-v4 > "$TMP_FILE"
curl -fsS https://www.cloudflare.com/ips-v6 >> "$TMP_FILE"

echo "Modo: $([ "$APPLY" = "1" ] && echo aplicar || echo dry-run)"
echo "SSH continuará liberado em ${SSH_PORT}/tcp."
echo "Regras planejadas: permitir 80/443 apenas dos ranges Cloudflare baixados agora."

while IFS= read -r cidr; do
  [ -n "$cidr" ] || continue
  echo "ufw allow from $cidr to any port 80,443 proto tcp"
done < "$TMP_FILE"

if [ "$APPLY" != "1" ]; then
  echo "Nada foi alterado. Execute APPLY=1 SSH_PORT=$SSH_PORT sh scripts/setup-cloudflare-firewall.sh para aplicar."
  exit 0
fi

ufw allow "${SSH_PORT}/tcp"
while IFS= read -r cidr; do
  [ -n "$cidr" ] || continue
  ufw allow from "$cidr" to any port 80,443 proto tcp
done < "$TMP_FILE"
ufw deny 80/tcp || true
ufw deny 443/tcp || true
ufw status verbose
