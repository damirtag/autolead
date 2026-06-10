.PHONY: up down restart rebuild logs logs-lead logs-espo logs-evolution ps health test tidy

# Compose

up:
	docker compose up -d

down:
	docker compose down

restart:
	docker compose restart lead-service

# Rebuild Go image and restart only the lead-service (fast iteration loop)
rebuild:
	docker compose build lead-service
	docker compose up -d --no-deps lead-service

# Logs

logs:
	docker compose logs -f

logs-lead:
	docker compose logs -f lead-service

logs-espo:
	docker compose logs -f espocrm

logs-evolution:
	docker compose logs -f evolution-api

# Status

ps:
	docker compose ps

health:
	curl -s http://localhost:9090/health | python3 -m json.tool

# Go development (run from lead-service/)

test:
	cd lead-service && go test ./...

tidy:
	cd lead-service && go mod tidy
