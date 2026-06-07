#!/bin/sh
set -eu

PORTS="${PORTS:-22 80 443 5432 8080 3000 8088 9000}"

echo "== Portas TCP/UDP em uso =="
if command -v ss >/dev/null 2>&1; then
  ss -tulpen || true
elif command -v netstat >/dev/null 2>&1; then
  netstat -tulpen || true
else
  echo "ss/netstat não encontrados."
fi

echo
echo "== Processos por porta =="
if command -v lsof >/dev/null 2>&1; then
  lsof -i -P -n || true
else
  echo "lsof não encontrado."
fi

echo
echo "== Containers em execução =="
if command -v docker >/dev/null 2>&1; then
  docker ps --format 'docker {{.Names}} {{.Ports}}' || true
fi
if command -v podman >/dev/null 2>&1; then
  podman ps --format 'podman {{.Names}} {{.Ports}}' || true
fi

is_listening() {
  port="$1"
  if command -v ss >/dev/null 2>&1; then
    ss -tuln | awk '{print $5}' | grep -Eq "[:.]${port}$"
  elif command -v lsof >/dev/null 2>&1; then
    lsof -i ":$port" -P -n >/dev/null 2>&1
  else
    return 2
  fi
}

echo
echo "== Verificação de conflitos =="
for port in $PORTS; do
  if is_listening "$port"; then
    echo "CONFLITO: porta $port está em uso."
  else
    echo "OK: porta $port livre."
  fi
done

echo
echo "== Sugestão de porta livre para publicação local =="
for candidate in 8088 8089 8090 9000 9001 10080; do
  if ! is_listening "$candidate"; then
    echo "Sugestão: FRONTEND_PORT=$candidate"
    exit 0
  fi
done
echo "Nenhuma porta candidata comum parece livre. Escolha manualmente após analisar a lista acima."
