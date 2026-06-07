# Deploy

Use `scripts/deploy.sh` no VPS. O script:

- exige `.env`;
- roda verificações de VPS e portas;
- faz `git pull --ff-only`;
- sobe Docker ou Podman Compose;
- não remove volumes;
- executa health check final;
- mostra logs do app se falhar.

Configure `COMPOSE_ENGINE=docker` ou `COMPOSE_ENGINE=podman`.
