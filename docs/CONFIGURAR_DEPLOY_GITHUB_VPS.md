# Configurar Deploy GitHub para VPS

1. Prepare o VPS: `sh scripts/setup-vps.sh`.
2. Verifique portas: `sh scripts/check-ports.sh`.
3. Neste VPS, `8088` já estava em uso por outro app. O MaisCont foi configurado em `127.0.0.1:8091`.
4. Configure firewall em dry-run: `sh scripts/setup-firewall.sh`.
5. Aplique somente após revisar: `APPLY=1 SSH_PORT=22 sh scripts/setup-firewall.sh`.
6. Configure Cloudflare com registro `A`, proxy laranja e SSL `Full` ou `Full (strict)`.
7. Gere chave SSH local: `ssh-keygen -t ed25519 -C maiscont-deploy`.
8. Adicione a chave pública em `/root/.ssh/authorized_keys` no VPS.
9. Adicione a chave privada no secret `VPS_SSH_KEY` do GitHub.
10. Configure os secrets `VPS_HOST`, `VPS_USER`, `VPS_PORT`, `VPS_PROJECT_PATH`, `DEPLOY_DOMAIN`, `DEPLOY_HEALTH_URL` e `COMPOSE_ENGINE`.
11. Configure mirror GitLab para GitHub conforme `docs/GITLAB_GITHUB_SYNC.md`.
12. Faça um commit na branch principal e acompanhe o workflow.
13. Rollback: use o commit anterior no GitHub/GitLab e faça novo push, ou restaure um backup do diretório `/opt/maiscont` e rode `sh scripts/deploy.sh`.
14. Logs: `docker compose logs -f --tail=200` ou `podman compose -f podman-compose.yml logs -f --tail=200`.
15. `.env` e banco são preservados porque não entram no Git e o deploy não executa `down -v`.
16. Para trocar variável, edite `.env` no VPS e rode `sh scripts/deploy.sh`.
17. Reinício manual: `docker compose up -d --build`.
18. Proxy reverso: aponte domínio para `127.0.0.1:8091`.
19. Proteja o IP público bloqueando portas internas e expondo apenas SSH, 80 e 443.
20. Erro de porta ocupada: rode `sh scripts/check-ports.sh`, ajuste `FRONTEND_PORT` e repita deploy.

## Secrets usados neste VPS

```txt
VPS_HOST=144.91.116.147
VPS_USER=root
VPS_PORT=22
VPS_PROJECT_PATH=/opt/maiscont
DEPLOY_DOMAIN=maiscont.zennitex.com.br
DEPLOY_HEALTH_URL=http://127.0.0.1:8091/health
COMPOSE_ENGINE=docker
```

O workflow envia um pacote `.tar.gz` para o VPS via SSH. Por isso ele funciona mesmo se o repositório GitLab/GitHub for privado e o VPS não tiver token para `git pull`.

O `scripts/deploy.sh` nao executa `git pull` por padrao. Para usar pull manual em outro ambiente, rode com:

```bash
DEPLOY_USE_GIT=1 sh scripts/deploy.sh
```

## DNS

Crie no Cloudflare/DNS:

```txt
Tipo: A
Nome: maiscont
Conteúdo: 144.91.116.147
Proxy: ligado, se usar Cloudflare
```

Depois que o DNS resolver, acesse:

```txt
http://maiscont.zennitex.com.br
```

Para HTTPS, emita o certificado pelo painel/Nginx/Certbot após o DNS apontar para o VPS.
