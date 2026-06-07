# Deploy GitHub Actions para VPS

O workflow único fica em `.github/workflows/deploy.yml`.

## Secrets

Configure no GitHub:

```txt
VPS_HOST=144.91.116.147
VPS_USER=root
VPS_PORT=22
VPS_PROJECT_PATH=/opt/maiscont
VPS_SSH_KEY=<chave privada>
DEPLOY_DOMAIN=seudominio.com
DEPLOY_HEALTH_URL=http://127.0.0.1:8088/health
COMPOSE_ENGINE=docker
```

Use `COMPOSE_ENGINE=podman` se o VPS usar Podman.

## Fluxo

1. Push na branch principal.
2. GitHub instala Go, roda `go test ./...` e build.
3. GitHub conecta por SSH.
4. O GitHub empacota o código e envia para o VPS por SSH.
5. O VPS executa `scripts/deploy.sh`.
6. O script verifica ambiente e portas.
7. O compose sobe com `up -d --build`.
8. O health check final precisa responder.

O deploy não sobrescreve `.env` e não remove volumes.
