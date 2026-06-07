# Inspeção do Projeto Atual e Sistema Legado

## Escopo

Esta inspeção consolida o estado encontrado antes da migração e o estado atual após a reconstrução. O sistema legado era um app Flask simples, concentrado em `main.py`, com templates Jinja em `templates/` e `requirements.txt`.

## Estrutura legada encontrada

```txt
main.py
requirements.txt
templates/
  base.html
  home.html
  pgdas.html
  balancete.html
  plano_contas.html
  layout_contas.html
  folha.html
  exportador.html
uploads/
outputs/
```

## Backend legado

- Linguagem: Python.
- Framework: Flask.
- Servidor: Waitress.
- Processamento tabular: Pandas, xlsxwriter, openpyxl.
- Processamento PDF: pdfplumber.
- Geração PDF: FPDF.
- Storage externo: Supabase Storage, quando `SUPABASE_URL` e `SUPABASE_KEY` existiam.

## Frontend legado

- Templates Jinja server-side.
- Tailwind via CDN.
- Font Awesome via CDN.
- Google Fonts via CDN.
- Layout com sidebar, dashboard e páginas por ferramenta.
- Cada página fazia upload via `fetch` para endpoints Flask.
- Cada página listava arquivos usando `/list-files`.
- Download via `/download/{filename}`.

## Rotas e endpoints legados

Páginas:

- `GET /`
- `GET /pgdas`
- `GET /balancete`
- `GET /plano-contas`
- `GET /layout-contas`
- `GET /folha`
- `GET /exportador`

Uploads:

- `POST /upload-exportador`
- `POST /upload`
- `POST /upload-plano`
- `POST /upload-balancete`
- `POST /upload-layout-contas`
- `POST /upload-folha`

Arquivos:

- `GET /download/{filename}`
- `GET /list-files`

## Banco e modelos de dados

Não havia banco relacional próprio no sistema legado.

Dados operacionais:

- Uploads temporários em `uploads/`.
- Arquivos gerados em `outputs/`.
- Supabase Storage podia receber cópia dos arquivos gerados.
- `/list-files` listava Supabase quando configurado; caso contrário, listava `outputs/`.

No sistema novo:

- PostgreSQL próprio registra metadados em `processed_files`.
- Artefatos gerados persistem no volume `app_outputs`.
- Uploads temporários ficam no volume `app_uploads`.

## Autenticação e permissões

Não foi encontrado fluxo real de login, logout, cadastro, papéis ou permissões no legado.

O frontend antigo mostrava visualmente um usuário `Admin`, mas isso não era autenticação funcional.

## Telas e fluxos

- Dashboard central com atalhos.
- PGDAS-D: upload múltiplo de PDFs, loading, sucesso, erro e lista vazia.
- Balancete: upload múltiplo de PDFs, loading, sucesso, erro e lista vazia.
- Plano de Contas: upload múltiplo de PDFs, loading, sucesso, erro e lista vazia.
- Relatório Plano: upload de CSV/XLSX, geração de PDF, sucesso, erro e lista vazia.
- Exportador TXT: upload de CSV/XLSX, geração de TXT posicional, sucesso, erro e lista vazia.
- Folha & RH: upload múltiplo de PDF/CSV/XLSX, sucesso, erro e lista vazia.

## Integrações

- Supabase Storage era opcional e foi removido.
- CDNs do frontend foram removidas do fluxo principal.
- O backend novo usa `pdftotext`/Poppler no container para extração textual de PDF.

## Variáveis de ambiente legadas

- `SUPABASE_URL`
- `SUPABASE_KEY`
- `SUPABASE_BUCKET`
- `PORT`

## Variáveis atuais principais

- `APP_ENV`
- `APP_HOST`
- `APP_PORT`
- `FRONTEND_BIND_HOST`
- `FRONTEND_PORT`
- `POSTGRES_HOST`
- `POSTGRES_PORT`
- `POSTGRES_DB`
- `POSTGRES_USER`
- `POSTGRES_PASSWORD`
- `DATABASE_URL`
- `STORAGE_DIR`
- `UPLOAD_DIR`
- `FRONTEND_DIR`
- `CORS_ALLOWED_ORIGINS`
- `DEPLOY_HEALTH_URL`

## Portas

Legado:

- `PORT`, fallback `8090`.

Atual:

- Container app: `8080`.
- Publicação local/proxy padrão: `127.0.0.1:8088`.
- VPS atual: `127.0.0.1:8091`, porque `8088` já estava ocupada.
- PostgreSQL: `5432` apenas na rede interna do compose do MaisCont.

## Regras de negócio críticas

- Extração de valores de PGDAS.
- Detecção de cabeçalhos e sinônimos de colunas no exportador TXT.
- Layout TXT posicional com campos fixos.
- Extração de plano de contas por padrões de conta analítica.
- Extração de balancete com débitos, créditos, saldos e indicadores D/C.
- Extração de folha por rubricas, tipo sugerido e valores.
- Geração de XLSX/PDF/TXT com nomes no padrão legado.
- Listagem e download dos arquivos gerados.

## Estado atual

O sistema atual está reconstruído em Go, com frontend estático, PostgreSQL próprio, Docker/Podman Compose, deploy GitHub Actions e documentação operacional. As rotas legadas continuam disponíveis como camada de compatibilidade.
