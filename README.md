# MaisCont PRO

Aplicação para converter documentos contábeis em XLSX, PDF e TXT posicional. O backend foi reconstruído em Go, o frontend é estático e o armazenamento usa PostgreSQL próprio mais volumes locais persistentes.

## Stack

- Go HTTP server com rotas `/api/v1`
- PostgreSQL 16 via Docker/Podman Compose
- Frontend estático em `web/frontend`
- Poppler `pdftotext` para extração de texto de PDF
- Excelize para geração/leitura XLSX

## Rodar localmente

Pré-requisitos: Go 1.22+, PostgreSQL acessível e `pdftotext` instalado (`poppler-utils`).

```bash
cp .env.example .env
go mod tidy
go run ./cmd/server
```

Health checks:

```bash
curl http://127.0.0.1:8080/health
curl http://127.0.0.1:8080/ready
```

## Docker

```bash
cp .env.example .env
docker compose up -d --build
```

A aplicação fica publicada por padrão em `127.0.0.1:8088`. O PostgreSQL não é publicado no host.

Se o Docker retornar `Cannot connect to the Docker daemon`, rode:

```bash
sh scripts/local-doctor.sh
```

Veja também `docs/RODAR_LOCAL.md`.

## Podman

```bash
cp .env.example .env
podman compose -f podman-compose.yml up -d --build
```

## Comandos úteis

```bash
make dev
make build
make test
make docker-up
make docker-down
make podman-up
make podman-down
make check-ports
make check-vps
make local-doctor
make health
make backup-db
```

Os comandos `docker-down` e `podman-down` não removem volumes. Não use `down -v` sem backup.

## Endpoints

- `GET /health`
- `GET /ready`
- `GET /api/v1/files`
- `GET /api/v1/files/{filename}/download`
- `POST /api/v1/exportador/upload`
- `POST /api/v1/pgdas/upload`
- `POST /api/v1/plano-contas/upload`
- `POST /api/v1/balancete/upload`
- `POST /api/v1/layout-contas/upload`
- `POST /api/v1/folha/upload`
- `POST /api/v1/conversions/spreadsheet-to-pdf`
- `POST /api/v1/conversions/pdf-to-spreadsheet`
- `GET /api/v1/conversions/{id}/status`
- `GET /api/v1/conversions/{id}/download`

As rotas antigas do Flask foram mantidas para compatibilidade: `/upload`, `/upload-plano`, `/upload-balancete`, `/upload-layout-contas`, `/upload-folha`, `/upload-exportador`, `/list-files` e `/download/{filename}`.

## Conversoes

A tela `/conversoes` permite:

- Planilha para PDF: `.xlsx`, `.xls`, `.csv`, `.ods`.
- PDF para planilha: `.pdf` com texto extraivel para `.xlsx` ou `.csv`.

PDF escaneado/imagem retorna erro claro sobre necessidade de OCR; o sistema nao gera planilha inutil sem avisar.

## Deploy

O fluxo preparado é `VS Code -> GitLab -> GitHub -> GitHub Actions -> VPS`. Configure os secrets do GitHub e use `.github/workflows/deploy.yml`. O deploy chama `scripts/deploy.sh`, preserva `.env`, volumes e banco.

Secrets esperados:

```txt
VPS_HOST
VPS_USER
VPS_SSH_KEY
VPS_PORT
VPS_PROJECT_PATH
DEPLOY_DOMAIN
DEPLOY_HEALTH_URL
COMPOSE_ENGINE
```

## Proxy, firewall e Cloudflare

Consulte:

- `docs/REVERSE_PROXY.md`
- `docs/FIREWALL_E_SEGURANCA.md`
- `docs/CLOUDFLARE.md`
- `docs/CONFIGURAR_DEPLOY_GITHUB_VPS.md`
- `docs/AUDITORIA_ENTREGA_REPROVADA.md`
- `docs/RELATORIO_VISUAL.md`
- `docs/RELATORIO_CONVERSOES.md`
- `docs/MANUTENCAO.md`
- `docs/RODAR_LOCAL.md`
- `docs/INSPECAO_PROJETO_ATUAL.md`
- `docs/MATRIZ_PARIDADE_FUNCIONAL.md`
- `docs/CHECKLIST_PARIDADE.md`
- `docs/TESTES_REGRESSAO.md`
- `docs/PERFORMANCE.md`
- `docs/BANCO_DE_DADOS.md`

Em produção, publique a aplicação apenas em `127.0.0.1:8088` e exponha o domínio via proxy reverso com HTTPS.

## Estrutura

```txt
cmd/server              entrada do binário Go
internal/config         variáveis de ambiente
internal/database       PostgreSQL e migrations
internal/delivery/http  handlers e rotas
internal/service        storage e processadores
web/frontend            frontend estático
migrations              SQL idempotente
scripts                 deploy, VPS, portas e firewall
docs                    documentação operacional
```

## Segurança

Não versione `.env`, chaves SSH, dumps, backups ou senhas. O PostgreSQL fica apenas na rede interna dos containers. Use CORS restrito no `.env`.

## Licença

MIT. Veja `LICENSE`.
