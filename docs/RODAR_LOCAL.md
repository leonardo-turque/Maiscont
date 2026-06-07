# Rodar Localmente

O erro abaixo indica problema no ambiente Docker, não no projeto:

```txt
Cannot connect to the Docker daemon
```

Rode primeiro:

```bash
cd /var/home/leonardo/Juliana/maiscont
sh scripts/local-doctor.sh
```

## Opção 1: Docker Desktop

Use quando `docker context ls` mostrar `desktop-linux`.

```bash
systemctl --user start docker-desktop
sleep 10
docker context use desktop-linux
docker info
docker compose up -d --build
```

Se `docker info` continuar sem `Server`, abra o Docker Desktop pela interface gráfica e aguarde inicializar.

## Opção 2: Docker Engine

Use quando quiser o daemon Linux normal em `/var/run/docker.sock`.

Abra um terminal interativo, porque `sudo` precisa pedir senha:

```bash
sudo systemctl enable --now docker
docker context use default
docker info
docker compose up -d --build
```

Se aparecer permissão negada:

```bash
sudo usermod -aG docker $USER
newgrp docker
```

## Opção 3: Podman

No seu log, `podman compose` está usando o plugin `docker-compose` como provider. Nesse modo, o socket do Podman precisa estar ativo:

```bash
systemctl --user enable --now podman.socket
export DOCKER_HOST=unix:///run/user/$(id -u)/podman/podman.sock
podman compose -f podman-compose.yml up -d --build
```

Alternativa: instale `podman-compose` nativo e rode:

```bash
podman-compose -f podman-compose.yml up -d --build
```

## Acessar

Quando subir:

```txt
http://127.0.0.1:8088
```

Checks:

```bash
curl http://127.0.0.1:8088/health
curl http://127.0.0.1:8088/ready
```
