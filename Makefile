# Makefile de desenvolvimento. Pensado pra reduzir comandos repetidos
# durante o dia-a-dia e padronizar o que vai pro CI mais tarde.

.PHONY: help up down restart logs ps psql redis-cli rmq core-build core-run \
        edge-install edge-dev migrate-up migrate-status seed clean

help:
	@echo "Comandos disponíveis:"
	@echo "  make up          - sobe toda a stack (postgres/redis/rabbit/edge/core)"
	@echo "  make down        - derruba stack mantendo volumes"
	@echo "  make restart     - down + up"
	@echo "  make logs        - tail dos logs de edge e core"
	@echo "  make ps          - status dos containers"
	@echo "  make psql        - shell SQL no postgres"
	@echo "  make redis-cli   - shell no redis"
	@echo "  make rmq         - abre http://localhost:15672 (rabbit mgmt)"
	@echo "  make migrate-up  - aplica migrations no banco"
	@echo "  make seed        - popula categorias iniciais"
	@echo "  make edge-dev    - edge em watch fora do compose"
	@echo "  make core-run    - core fora do compose"
	@echo "  make clean       - down + remove volumes"

up:
	docker compose up -d

down:
	docker compose down

restart: down up

logs:
	docker compose logs -f rolezin-edge rolezin-core

ps:
	docker compose ps

psql:
	docker compose exec postgres psql -U rolezin -d rolezin

redis-cli:
	docker compose exec redis redis-cli

rmq:
	@echo "RabbitMQ Management: http://localhost:15672 (rolezin / rolezin)"
	@open http://localhost:15672 || true

migrate-up:
	docker compose exec rolezin-core /app/bin/migrate up

migrate-status:
	docker compose exec rolezin-core /app/bin/migrate status

seed:
	docker compose exec postgres psql -U rolezin -d rolezin \
		-f /docker-entrypoint-initdb.d/00-init.sql

edge-install:
	cd apps/rolezin-edge && npm install

edge-dev:
	cd apps/rolezin-edge && npm run start:dev

core-build:
	cd services/rolezin-core && go build -o bin/core ./cmd/core

core-run:
	cd services/rolezin-core && go run ./cmd/core

clean:
	docker compose down -v
