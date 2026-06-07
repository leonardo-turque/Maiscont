# Cloudflare

1. Crie um registro `A` apontando o domínio para `144.91.116.147`.
2. Ative o proxy laranja.
3. Em SSL/TLS, use `Full` ou `Full (strict)` se houver certificado válido no proxy.
4. Configure WAF básico para bloquear países/ASN indesejados, limitar taxa e proteger paths administrativos.
5. Teste DNS com `dig seudominio.com` e confirme IPs Cloudflare.
6. Configure o proxy reverso local para emitir/renovar certificados.

Para ocultar o IP de origem, não exponha portas internas e considere liberar 80/443 apenas para ranges Cloudflare conforme `docs/FIREWALL_E_SEGURANCA.md`.
