# Manutenção, Backup e Restore

## Backup PostgreSQL

Docker:

```bash
docker compose exec postgres pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB" > backup-maiscont.sql
```

Podman:

```bash
podman compose -f podman-compose.yml exec postgres pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB" > backup-maiscont.sql
```

Guarde o backup fora do repositório.

## Backup dos arquivos gerados

Os arquivos ficam no volume `app_outputs`. Copie com `docker cp`/`podman cp` ou faça backup do volume pelo método padrão do seu operador.

## Restore PostgreSQL

```bash
cat backup-maiscont.sql | docker compose exec -T postgres psql -U "$POSTGRES_USER" "$POSTGRES_DB"
```

## Reset manual

Não há reset automático. Se for necessário destruir dados, faça backup antes e execute comandos manuais explícitos. Nunca use `docker compose down -v` em deploy normal.

## Logs

```bash
docker compose logs -f --tail=200
podman compose -f podman-compose.yml logs -f --tail=200
```

## Atualização de ambiente

Edite `.env` no VPS, preserve o arquivo fora do Git e rode `sh scripts/deploy.sh`.
