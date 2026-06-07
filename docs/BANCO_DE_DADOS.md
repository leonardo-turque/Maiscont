# Banco de Dados

## Visão geral

O MaisCont usa PostgreSQL próprio no Compose. O banco sobe como serviço `postgres` e não é publicado no host.

## Compose

Serviço:

```txt
postgres
```

Volume persistente:

```txt
postgres_data
```

Rede:

```txt
maiscont_private
```

## Variáveis

```env
POSTGRES_HOST=postgres
POSTGRES_PORT=5432
POSTGRES_DB=maiscont
POSTGRES_USER=maiscont
POSTGRES_PASSWORD=change-me
DATABASE_URL=postgres://maiscont:change-me@postgres:5432/maiscont?sslmode=disable
```

## Tabelas

### processed_files

Armazena metadados dos arquivos processados.

```sql
create table if not exists processed_files (
  id bigserial primary key,
  name text not null unique,
  kind text not null default '',
  content_type text not null default '',
  size_bytes bigint not null default 0,
  path text not null,
  created_at timestamptz not null default now()
);
```

Índice:

```sql
create index if not exists idx_processed_files_created_at
on processed_files (created_at desc);
```

## Migrations

As migrations ficam em `migrations/` e são executadas pelo app na inicialização. São idempotentes e usam `if not exists`.

## Backup

Docker:

```bash
sh scripts/backup-db.sh
```

Podman:

```bash
COMPOSE_ENGINE=podman sh scripts/backup-db.sh
```

Os backups são criados em `backups/` e são ignorados pelo Git.

## Restore

O restore exige confirmação explícita:

```bash
BACKUP_FILE=backups/maiscont-YYYYmmddHHMMSS.sql CONFIRM_RESTORE=1 sh scripts/restore-db.sh
```

## Reset manual perigoso

Não há reset automático. Se for necessário destruir dados, faça backup antes e use um comando manual fora do deploy normal. Nunca execute automaticamente:

```bash
docker compose down -v
podman compose down -v
rm -rf postgres_data
DROP DATABASE
TRUNCATE geral
```

## Exposição pública

O PostgreSQL do MaisCont não deve ser publicado em `0.0.0.0`. No Compose atual ele fica apenas na rede interna.
