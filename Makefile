.PHONY: up down build test logs ps shell-db

COMPOSE = docker-compose

up:
	$(COMPOSE) up --build -d
	@echo "services started"

down:
	$(COMPOSE) down --volumes

build:
	docker build -t number-service:local .

logs:
	$(COMPOSE) logs -f

ps:
	$(COMPOSE) ps

test:
	go test ./...

shell-db:
	$(COMPOSE) exec db psql -U postgres -d numbersdb
