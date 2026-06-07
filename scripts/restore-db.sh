#!/bin/sh
set -eu

ENGINE="${COMPOSE_ENGINE:-docker}"
BACKUP_FILE="${BACKUP_FILE:-}"
CONFIRM_RESTORE="${CONFIRM_RESTORE:-0}"

if [ -z "$BACKUP_FILE" ]; then
  echo "Informe BACKUP_FILE=backups/arquivo.sql"
  exit 1
fi

if [ ! -f "$BACKUP_FILE" ]; then
  echo "Backup não encontrado: $BACKUP_FILE"
  exit 1
fi

if [ "$CONFIRM_RESTORE" != "1" ]; then
  echo "Restore pode alterar dados existentes."
  echo "Execute com CONFIRM_RESTORE=1 para confirmar."
  exit 1
fi

if [ "$ENGINE" = "podman" ]; then
  COMPOSE="podman compose -f podman-compose.yml"
else
  COMPOSE="docker compose"
fi

echo "Restaurando backup: $BACKUP_FILE"
$COMPOSE exec -T postgres sh -c 'psql -U "$POSTGRES_USER" "$POSTGRES_DB"' < "$BACKUP_FILE"
echo "Restore concluído."
