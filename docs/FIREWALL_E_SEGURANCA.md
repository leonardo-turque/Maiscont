# Firewall e Segurança

Política recomendada:

- Entrada negada por padrão.
- SSH liberado na porta correta.
- HTTP 80 e HTTPS 443 liberados para o proxy/certificados.
- PostgreSQL 5432 bloqueado publicamente.
- Portas internas 8080 e 8088 bloqueadas publicamente quando o proxy é local.
- Saída permitida por padrão.

## Script seguro

Visualizar plano sem aplicar:

```bash
sh scripts/setup-firewall.sh
```

Aplicar com UFW:

```bash
APPLY=1 SSH_PORT=22 sh scripts/setup-firewall.sh
```

O script salva estado UFW anterior em `firewall-backups/` e não remove regras de outros apps.

## Cloudflare

Para restringir 80/443 aos IPs da Cloudflare, use o script opcional em modo dry-run primeiro:

```bash
sh scripts/setup-cloudflare-firewall.sh
APPLY=1 SSH_PORT=22 sh scripts/setup-cloudflare-firewall.sh
```

Não aplique essa restrição se ainda precisar acessar o domínio sem proxy Cloudflare.
