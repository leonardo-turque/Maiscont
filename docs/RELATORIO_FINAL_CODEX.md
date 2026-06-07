# Relatorio Final Codex

## Problemas encontrados

- A entrega anterior tinha backend Go e deploy, mas o frontend ainda parecia simples demais.
- O layout antigo foi pouco alterado e nao havia design system real em `web/frontend/src`.
- Conversao de arquivos nao tinha tela dedicada com preview, progresso, historico e avisos.
- PDF escaneado precisava falhar com mensagem clara em vez de gerar planilha inutil.
- O deploy por pacote precisava evitar `git pull` no VPS por padrao.

## O que foi corrigido

- Frontend antigo em `web/frontend/assets` removido.
- SPA nova criada em:
  - `web/frontend/src/components/ui`
  - `web/frontend/src/layouts`
  - `web/frontend/src/pages`
  - `web/frontend/src/styles`
- Dashboard, ferramentas antigas e tela `/conversoes` redesenhados.
- Endpoints de conversao criados:
  - `POST /api/v1/conversions/spreadsheet-to-pdf`
  - `POST /api/v1/conversions/pdf-to-spreadsheet`
  - `GET /api/v1/conversions/{id}/status`
  - `GET /api/v1/conversions/{id}/download`
- Conversoes implementadas em `internal/conversion`.
- Fixtures adicionadas em `testdata/conversions`.
- Testes adicionados para conversoes e limite de upload.
- Dockerfile/Containerfile agora instalam LibreOffice e Poppler.
- Workflow GitHub valida backend, build e frontend novo.
- `scripts/deploy.sh` usa codigo enviado por pacote e so faz `git pull` se `DEPLOY_USE_GIT=1`.

## Telas redesenhadas

- `/`
- `/pgdas`
- `/balancete`
- `/plano-contas`
- `/layout-contas`
- `/exportador`
- `/folha`
- `/conversoes`

## Funcoes preservadas

- PGDAS-D: upload multiplo PDF -> XLSX.
- Balancete: upload multiplo PDF -> XLSX consolidado.
- Plano de Contas: PDF -> XLSX.
- Relatorio Plano: CSV/XLSX -> PDF.
- Exportador TXT: CSV/XLSX -> TXT posicional.
- Folha & RH: PDF/CSV/XLSX -> XLSX.
- Listagem de arquivos.
- Download de arquivos.
- Rotas legadas do Flask mantidas por compatibilidade.

## Conversores corrigidos

Planilha -> PDF:

- Usa LibreOffice headless no container para melhor preservacao de layout.
- Possui fallback interno para XLSX/CSV.
- Retorna status, download, preview basica, linhas, colunas e aviso tecnico.

PDF -> planilha:

- Usa Poppler `pdftotext -layout`.
- Detecta blocos de tabela.
- Gera XLSX com abas quando houver blocos separados.
- Gera CSV quando solicitado.
- Retorna preview dos dados extraidos.
- PDF escaneado retorna HTTP 400 com mensagem sobre OCR.

## Testes executados

Na VPS, em `/opt/maiscont`:

```bash
docker run --rm -v /opt/maiscont:/src -w /src node:20-alpine sh -c 'find web/frontend/src -name "*.js" -print0 | xargs -0 -n1 node --check'
docker run --rm -v /opt/maiscont:/src -w /src golang:1.22-bookworm sh -c 'apt-get update >/dev/null && apt-get install -y poppler-utils >/dev/null && go test ./...'
```

Resultado:

- JS syntax check: OK.
- `go test ./...`: OK.
- `internal/conversion`: OK.
- `internal/delivery/http`: OK.
- `internal/service`: OK.

Testes HTTP executados na VPS:

- `GET http://127.0.0.1:8091/health`: OK.
- `GET http://127.0.0.1:8091/ready`: OK.
- Rotas `/`, `/pgdas`, `/balancete`, `/plano-contas`, `/layout-contas`, `/exportador`, `/folha`, `/conversoes`: HTTP 200.
- Planilha -> PDF com `sample-simple.xlsx`: completed, PDF 13 KB, `Content-Type: application/pdf`.
- PDF -> XLSX com `sample-table.pdf`: completed, preview com 5 linhas e 4 colunas, download XLSX 6.3 KB.
- PDF -> CSV com `sample-table.pdf`: completed.
- PDF escaneado com `sample-scanned-warning.pdf`: HTTP 400 com mensagem de OCR/texto nao extraivel.
- Upload invalido `invalid.txt`: HTTP 400 com erro de formato.

## Deploy

Deploy realizado na VPS:

- Caminho: `/opt/maiscont`.
- App: `maiscont-app-1`.
- Banco do MaisCont: `maiscont-postgres-1`.
- Porta do app: `127.0.0.1:8091 -> 8080/tcp`.
- Health final: OK.
- Proxy por Host header `maiscont.zennitex.com.br`: OK localmente no Nginx.

O PostgreSQL do MaisCont nao esta publicado no host; aparece apenas como `5432/tcp` interno no Docker. A porta publica `0.0.0.0:5432` pertence ao container existente `supabase-db` e nao foi alterada.

## Como rodar local

Docker:

```bash
cp .env.example .env
docker compose up -d --build
```

Podman:

```bash
cp .env.example .env
podman compose -f podman-compose.yml up -d --build
```

Go local:

```bash
cp .env.example .env
go mod tidy
go run ./cmd/server
```

Para Go local, instale PostgreSQL acessivel e `poppler-utils`. Para melhor planilha -> PDF, instale LibreOffice.

## Como testar conversao

Planilha -> PDF:

```bash
curl -fsS \
  -F "file=@testdata/conversions/sample-simple.xlsx" \
  -F "orientation=auto" \
  -F "fitToWidth=true" \
  http://127.0.0.1:8088/api/v1/conversions/spreadsheet-to-pdf
```

PDF -> XLSX:

```bash
curl -fsS \
  -F "file=@testdata/conversions/sample-table.pdf" \
  -F "output=xlsx" \
  http://127.0.0.1:8088/api/v1/conversions/pdf-to-spreadsheet
```

PDF escaneado:

```bash
curl -i \
  -F "file=@testdata/conversions/sample-scanned-warning.pdf" \
  -F "output=xlsx" \
  http://127.0.0.1:8088/api/v1/conversions/pdf-to-spreadsheet
```

## Como fazer deploy automatico

Fluxo preparado:

```txt
VS Code -> GitLab -> GitHub -> GitHub Actions -> VPS
```

1. Configure mirror GitLab -> GitHub conforme `docs/GITLAB_GITHUB_SYNC.md`.
2. Configure secrets no GitHub conforme `docs/CONFIGURAR_DEPLOY_GITHUB_VPS.md`.
3. Faca push na branch `main` ou `master`.
4. O workflow roda testes, empacota o projeto, envia para a VPS e executa `scripts/deploy.sh`.
5. O deploy preserva `.env`, banco e volumes.

## Pendencias reais

- DNS publico ainda depende do registro A `maiscont.zennitex.com.br -> 144.91.116.147`.
- HTTPS depende de certificado apos o DNS resolver.
- Prints automaticos nao foram gerados porque nao ha browser/Playwright instalado no ambiente local; a validacao visual esta documentada em `docs/RELATORIO_VISUAL.md`.
- OCR para PDF escaneado nao foi implementado; o sistema avisa corretamente que OCR e necessario.
- Validacao com documentos reais de cada cliente ainda e recomendada para PGDAS, balancete, plano e folha, porque PDFs contabeis variam muito por emissor/layout.
