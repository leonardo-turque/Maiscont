# Reverse Proxy

A aplicação publica por padrão:

```txt
127.0.0.1:8088 -> container app:8080
```

O backend e o frontend são servidos pelo mesmo processo Go. Use domínio e HTTPS no proxy.

## Nginx Proxy Manager

1. Crie Proxy Host para `seudominio.com`.
2. Forward hostname: `127.0.0.1`.
3. Forward port: `8088`.
4. Ative Websockets se desejar, embora o app não dependa disso.
5. Em SSL, solicite certificado Let's Encrypt e force HTTPS.

## Nginx manual

```nginx
server {
  listen 80;
  server_name seudominio.com;
  return 301 https://$host$request_uri;
}

server {
  listen 443 ssl http2;
  server_name seudominio.com;

  location / {
    proxy_pass http://127.0.0.1:8088;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
  }
}
```

## Caddy

```caddyfile
seudominio.com {
  reverse_proxy 127.0.0.1:8088
}
```

Teste com `curl -I https://seudominio.com/health`.
