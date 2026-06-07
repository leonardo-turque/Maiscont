# Preparação do VPS

Dados informados para documentação:

```txt
VPS_HOST=144.91.116.147
VPS_USER=root
VPS_PORT=22
```

Não grave senha em arquivo. Use senha apenas para instalar a chave SSH inicialmente.

## Passos

1. Acesse o VPS por SSH.
2. Rode `sh scripts/setup-vps.sh` como root.
3. Crie a pasta do projeto, por exemplo `/opt/maiscont`.
4. Clone o repositório ou deixe o deploy usar a pasta já clonada.
5. Crie `.env` a partir de `.env.example`.
6. Rode `sh scripts/check-vps.sh`.
7. Rode `sh scripts/check-ports.sh`.
8. Configure proxy reverso para `127.0.0.1:8088`.
9. Suba com `docker compose up -d --build` ou `podman compose -f podman-compose.yml up -d --build`.

O script não apaga dados, volumes ou bancos existentes.
