COMPOSE = docker compose

VPS_COMPOSE = $(COMPOSE) \
	-f docker-compose.yml \
	-f docker-compose.vps.yml

EXPORTERS_COMPOSE = $(VPS_COMPOSE) \
	-f docker-compose.exporters.yml

MONITORING_COMPOSE = $(COMPOSE) \
	-p api-monitoring \
	-f docker-compose.monitoring.yml

.PHONY: dev dev-stop deploy exporters exporters-stop monitoring monitoring-stop

dev:
	$(COMPOSE) up -d --build

dev-stop:
	$(COMPOSE) stop

deploy:
	$(EXPORTERS_COMPOSE) up -d --build

exporters:
	$(EXPORTERS_COMPOSE) up -d --no-recreate \
		postgres-exporter node-exporter cadvisor

exporters-stop:
	$(EXPORTERS_COMPOSE) stop \
		postgres-exporter node-exporter cadvisor

monitoring:
	$(MONITORING_COMPOSE) up -d

monitoring-stop:
	$(MONITORING_COMPOSE) stop