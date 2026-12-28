COMPOSE = docker compose

COMPOSE_VPS = $(COMPOSE) -f docker-compose.vps.yml
MONITOR_VPS = $(COMPOSE) -f monitoring.vps.yml

COMPOSE_LOCAL = $(COMPOSE) -f docker-compose.local.yml
MONITOR_LOCAL = $(COMPOSE) -f monitoring.local.yml

# VPS
build-api:
	$(COMPOSE_VPS) up -d --build --no-deps api
up:
	$(COMPOSE_VPS) up -d
restart:
	$(COMPOSE_VPS) restart
stop:
	$(COMPOSE_VPS) stop
down:
	$(COMPOSE_VPS) down
monitor:
	$(MONITOR_VPS) up -d
stop-monitor:
	$(MONITOR_VPS) stop
down-monitor:
	$(MONITOR_VPS) down
restart-api:
	$(COMPOSE_VPS) restart go-api
restart-db:
	$(COMPOSE_VPS) restart postgres-db


# Local
l-build-api:
	$(COMPOSE_LOCAL) up -d --build api
l-up:
	$(COMPOSE_LOCAL) up -d
l-restart:
	$(COMPOSE_LOCAL) restart
l-stop:
	$(COMPOSE_LOCAL) stop
l-down:
	$(COMPOSE_LOCAL) down
l-monitor:
	$(MONITOR_LOCAL) up -d
l-stop-monitor:
	$(MONITOR_LOCAL) stop
l-down-monitor:
	$(MONITOR_LOCAL) down
l-restart-api:
	$(COMPOSE_LOCAL) restart go-api
l-restart-db:
	$(COMPOSE_LOCAL) restart postgres-db




