<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/docusaurus/static/img/logo-opensource-1-dark.png">
  <img alt="EPOS Platform open source" src="docs/docusaurus/static/img/logo-opensource-1-light.png" width="400">
</picture>

# EPOS Platform

EPOS Platform is an open-source, service-based system for integrating, discovering, and visualizing geospatial data.

For user guides, installation, and system reference, visit the [documentation](https://epos-eric.github.io/epos-platform/). To deploy the platform without developing it, start with the [quickstart](https://epos-eric.github.io/epos-platform/documentation/quickstart).

## Local development

Prerequisites: [Docker](https://docs.docker.com/get-started/get-docker/) with Compose, [Tilt](https://tilt.dev/), and Make.

```sh
cp -n docker/local/.env.example docker/local/.env
cp -n docker/local/orchestrator-config.yaml.example docker/local/orchestrator-config.yaml
make up
```

Tilt builds and runs the services defined in `docker/local/docker-compose.yaml`. It watches source files and applies updates to the affected containers. Use the Tilt UI to inspect resources and logs.

Run `make seed-local` after the stack is ready to load the local example catalog.

- Platform: http://localhost:32000
- Backoffice: http://localhost:34000
- Orchestrator API: http://localhost:33000
- Grafana: http://localhost:36000

Stop the stack with `make down`. **`make clean` also removes local data volumes.**

## Common commands

```sh
make test-backend       # Backend tests
make test-frontend      # Frontend tests
make lint               # Lint configured modules
make test-integration   # Integration tests against the running local stack
```

Run individual module commands from their directories; see their Makefiles and READMEs for details.

## Repository

- `apps/` — frontend applications
- `services/` — backend services
- `packages/` — shared libraries and assets
- `cli/` — deployment and management CLI
- `docker/` and `helm/` — local development and deployment configuration
- `docs/docusaurus/` — documentation site
