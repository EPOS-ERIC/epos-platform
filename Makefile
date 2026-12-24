ORCHESTRATOR_DIR := services/orchestrator
SCIENTIFIC_METADATA_DIR := services/scientific-metadata
PORTAL_CONFIGURATOR_DIR := services/portal-configurator
DATA_ACCESSOR_DIR := services/data-accessor
CONVERTER_DIR := services/converter
OSS_AAI_SERVICE_DIR := services/oss-aai-service
CLI_DIR := cli
BACKOFFICE_DIR := apps/backoffice
PLATFORM_LEGACY_DIR := apps/platform-legacy

run-cli:
	$(MAKE) -C $(CLI_DIR) run

up: 
	tilt up $(TILT_CONTEXT_ARG)

down:
	tilt down $(TILT_CONTEXT_ARG)

clean: down
	docker volume rm -f local_data-accessor-db-data local_oss-aai-data local_scientific-metadata-db-data local_portal-configurator-db-data local_platform-legacy-node-modules local_converter-db-data local_converter-plugins

seed-local:
	@$(MAKE) --silent get-dev-token | docker run --rm -i --name epos-seed-dev \
		--add-host host.docker.internal:host-gateway \
		-v "$(CURDIR)/packages/scripts:/seed:ro" \
		python:3.14-alpine python -u /seed/seed-dev.py

ci:
	+$(MAKE) ci-images
	$(MAKE) ci-start
ci-images:
	+$(MAKE) -j ci-orchestrator-image ci-scientific-metadata-image ci-data-accessor-image ci-converter-image ci-portal-configurator-image ci-oss-aai-image
ci-start:
	docker compose -f docker/ci/docker-compose.yaml up -d --wait orchestrator-service scientific-metadata-service data-accessor-service converter-service portal-configurator-service oss-aai-service
ci-orchestrator-image:
	+$(MAKE) -C $(ORCHESTRATOR_DIR) docker
ci-scientific-metadata-image:
	+$(MAKE) -C $(SCIENTIFIC_METADATA_DIR) docker
ci-data-accessor-image:
	+$(MAKE) -C $(DATA_ACCESSOR_DIR) docker
ci-converter-image:
	+$(MAKE) -C $(CONVERTER_DIR) docker
ci-portal-configurator-image:
	+$(MAKE) -C $(PORTAL_CONFIGURATOR_DIR) docker
ci-oss-aai-image:
	+$(MAKE) -C $(OSS_AAI_SERVICE_DIR) docker

test-backend:
	+$(MAKE) -j test-orchestrator test-scientific-metadata test-portal-configurator test-data-accessor test-converter test-oss-aai-service test-cli
test-frontend:
	+$(MAKE) -j test-backoffice test-platform-legacy
test-orchestrator:
	$(MAKE) -C $(ORCHESTRATOR_DIR) test
test-scientific-metadata:
	$(MAKE) -C $(SCIENTIFIC_METADATA_DIR) test
test-portal-configurator:
	$(MAKE) -C $(PORTAL_CONFIGURATOR_DIR) test
test-data-accessor:
	$(MAKE) -C $(DATA_ACCESSOR_DIR) test
test-converter:
	$(MAKE) -C $(CONVERTER_DIR) test
test-oss-aai-service:
	$(MAKE) -C $(OSS_AAI_SERVICE_DIR) test
test-cli:
	$(MAKE) -C $(CLI_DIR) test
test-backoffice:
	$(MAKE) -C $(BACKOFFICE_DIR) test
test-platform-legacy:
	$(MAKE) -C $(PLATFORM_LEGACY_DIR) test

lint:
	+$(MAKE) -j lint-orchestrator lint-data-accessor lint-converter lint-oss-aai-service lint-scientific-metadata lint-portal-configurator lint-cli lint-platform-legacy
lint-orchestrator:
	$(MAKE) -C $(ORCHESTRATOR_DIR) lint
lint-data-accessor:
	$(MAKE) -C $(DATA_ACCESSOR_DIR) lint
lint-converter:
	$(MAKE) -C $(CONVERTER_DIR) lint
lint-oss-aai-service:
	$(MAKE) -C $(OSS_AAI_SERVICE_DIR) lint
lint-scientific-metadata:
	$(MAKE) -C $(SCIENTIFIC_METADATA_DIR) lint
lint-portal-configurator:
	$(MAKE) -C $(PORTAL_CONFIGURATOR_DIR) lint
lint-cli:
	$(MAKE) -C $(CLI_DIR) lint
lint-platform-legacy:
	$(MAKE) -C $(PLATFORM_LEGACY_DIR) lint

generate:
	+$(MAKE) -j generate-orchestrator generate-scientific-metadata generate-data-accessor generate-converter generate-protobuf generate-portal-configurator generate-cli
generate-orchestrator:
	$(MAKE) -C $(ORCHESTRATOR_DIR) generate
generate-scientific-metadata:
	$(MAKE) -C $(SCIENTIFIC_METADATA_DIR) generate
generate-portal-configurator:
	$(MAKE) -C $(PORTAL_CONFIGURATOR_DIR) generate
generate-data-accessor:
	$(MAKE) -C $(DATA_ACCESSOR_DIR) generate
generate-converter:
	$(MAKE) -C $(CONVERTER_DIR) generate
generate-protobuf:
	$(MAKE) -C packages/protobuf generate
generate-cli:
	$(MAKE) -C $(CLI_DIR) generate

# Space-separated pytest paths or node IDs; empty runs full discovery.
TESTS ?=
DEBUG ?= 0
test-integration:
	@docker run --rm \
		--add-host host.docker.internal:host-gateway \
		-v "$(CURDIR):/work:ro" \
		-w /work/tests/contract \
		-e ORCHESTRATOR_API_URL=http://host.docker.internal:33000/v1 \
		-e AAI_URL=http://host.docker.internal:35000 \
		-e INTEGRATION_DEBUG=$(DEBUG) \
		-e PYTHONDONTWRITEBYTECODE=1 \
		-e PYTEST_DISABLE_PLUGIN_AUTOLOAD=1 \
		--entrypoint python \
		ghcr.io/schemathesis/schemathesis:latest \
		-m pytest -p no:cacheprovider --show-capture=no -ra --durations=10 \
		--color=$(shell if test -t 2 && test -z "$$NO_COLOR"; then printf yes; else printf no; fi) \
		$(if $(filter 1,$(DEBUG)),-v -s) $(TESTS)

eval-backoffice-chat:
	docker build -t epos-backoffice-chat-eval:local tests/chat-eval
	@$(MAKE) --silent get-dev-token | docker run --rm -i \
		--add-host host.docker.internal:host-gateway \
		-e EVAL_LABEL -e EVAL_CASE \
		epos-backoffice-chat-eval:local

get-dev-token:
	curl -s -X POST http://localhost:35000/oauth/token \
		-u local-dev-client:dev-secret \
		-d grant_type=password \
		-d username=admin@admin.org \
		-d password=adminadmin

.PHONY: up ci ci-images ci-start ci-orchestrator-image ci-scientific-metadata-image ci-data-accessor-image ci-converter-image ci-portal-configurator-image ci-oss-aai-image down seed-local clean test test-orchestrator test-scientific-metadata test-portal-configurator test-data-accessor test-converter test-oss-aai-service test-cli test-backoffice test-platform-legacy lint lint-orchestrator lint-data-accessor lint-converter lint-oss-aai-service lint-scientific-metadata lint-portal-configurator lint-cli lint-platform-legacy test-integration get-dev-token generate generate-orchestrator generate-scientific-metadata generate-portal-configurator generate-data-accessor generate-converter generate-protobuf generate-cli eval-backoffice-chat
