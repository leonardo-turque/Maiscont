# Performance

## Pontos lentos encontrados

- O legado processava PDFs em Python com `pdfplumber`, o que podia consumir bastante CPU em arquivos grandes.
- O frontend antigo carregava dependências de CDN em cada página.
- Cada tela fazia listagem completa de arquivos e filtrava no cliente.
- Não havia timeout explícito de servidor HTTP.
- Não havia banco próprio para metadados.

## Otimizações aplicadas

- Backend compilado em Go.
- Servidor HTTP com timeouts de leitura, escrita e idle.
- Health/readiness leves.
- Frontend estático sem dependências de runtime por CDN.
- PostgreSQL com índice em `processed_files(created_at desc)`.
- Storage local em volume, evitando round-trip para Supabase.
- Listagem local ordenada por modificação.
- Upload limitado por `MAX_UPLOAD_MB`.
- Dockerfile multi-stage com binário final enxuto.

## Consultas críticas

Tabela `processed_files`:

```sql
select name, kind, content_type, size_bytes, path, created_at
from processed_files
order by created_at desc, name asc;
```

Índice:

```sql
create index if not exists idx_processed_files_created_at
on processed_files (created_at desc);
```

## Melhorias no frontend

- Uma única aplicação estática serve todas as telas.
- Estados de loading, erro e vazio foram centralizados.
- As chamadas usam endpoints existentes e tratam erro JSON.
- A UI evita reload completo para navegação interna.

## Melhorias no backend

- Go substitui Flask/Waitress.
- Logs estruturados em JSON.
- Graceful shutdown.
- CORS configurável.
- Headers básicos de segurança.
- Readiness validando PostgreSQL.

## Como testar performance

Health:

```bash
time curl -fsS http://127.0.0.1:8091/health
```

Listagem:

```bash
time curl -fsS http://127.0.0.1:8091/list-files
```

Carga simples:

```bash
for i in $(seq 1 50); do curl -fsS http://127.0.0.1:8091/health >/dev/null & done; wait
```

Uploads devem ser testados com amostras reais grandes de cada tipo.
