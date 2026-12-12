COMPOSE = docker compose

VPS_COMPOSE = $(COMPOSE) \
	-f docker-compose.yml \
	-f docker-compose.vps.yml

.PHONY: dev dev-stop deploy

dev:
	$(COMPOSE) up -d --build

dev-stop:
	$(COMPOSE) stop

deploy:
	$(VPS_COMPOSE) up -d --build