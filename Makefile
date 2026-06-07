APP_BIN ?= bin/maiscont
COMPOSE_ENGINE ?= docker

.PHONY: dev build run test lint docker-up docker-down podman-up podman-down migrate-up migrate-down check-ports check-vps local-doctor setup-vps deploy logs health backup-db restore-db build-frontend reset-db-danger

dev:
	go run ./cmd/server

build:
	mkdir -p bin
	go build -trimpath -o $(APP_BIN) ./cmd/server

run: build
	$(APP_BIN)

test:
	go test ./...

lint:
	go vet ./...

build-frontend:
	test -f web/frontend/index.html

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

podman-up:
	podman compose -f podman-compose.yml up -d --build

podman-down:
	podman compose -f podman-compose.yml down

migrate-up:
	go run ./cmd/server

migrate-down:
	@echo "Migrations down não são automáticas para preservar dados."

check-ports:
	sh scripts/check-ports.sh

check-vps:
	sh scripts/check-vps.sh

local-doctor:
	sh scripts/local-doctor.sh

setup-vps:
	sh scripts/setup-vps.sh

deploy:
	sh scripts/deploy.sh

logs:
	$(COMPOSE_ENGINE) compose logs -f --tail=200

health:
	curl -fsS "$${DEPLOY_HEALTH_URL:-http://127.0.0.1:8088/health}"

backup-db:
	sh scripts/backup-db.sh

restore-db:
	sh scripts/restore-db.sh

reset-db-danger:
	@echo "Este alvo é intencionalmente destrutivo e não roda sem confirmação manual."
	@echo "Execute o reset diretamente com seu operador de container após backup."
