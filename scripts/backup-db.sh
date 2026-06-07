#!/bin/sh
set -eu

ENGINE="${COMPOSE_ENGINE:-docker}"
BACKUP_DIR="${BACKUP_DIR:-backups}"
TIMESTAMP="$(date +%Y%m%d%H%M%S)"
OUT_FILE="${BACKUP_DIR}/maiscont-${TIMESTAMP}.sql"

mkdir -p "$BACKUP_DIR"

if [ "$ENGINE" = "podman" ]; then
  COMPOSE="podman compose -f podman-compose.yml"
else
  COMPOSE="docker compose"
fi

echo "Criando backup PostgreSQL em $OUT_FILE"
$COMPOSE exec -T postgres sh -c 'pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB"' > "$OUT_FILE"
chmod 600 "$OUT_FILE"
echo "Backup concluído: $OUT_FILE"
