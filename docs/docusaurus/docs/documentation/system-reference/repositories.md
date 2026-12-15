---
title: Monorepo structure
---

# EPOS Platform monorepo

The EPOS Platform source code is maintained in one repository: [epos-platform](https://github.com/EPOS-ERIC/epos-platform). The folders below contain the main applications, services, and supporting code.

## Applications: `apps/`

Frontend applications live here:

- `apps/backoffice/` contains the Backoffice web application.
- `apps/platform-legacy/` contains the legacy Platform web application.

## Backend services: `services/`

Backend services live in separate folders:

- `services/orchestrator/`
- `services/converter/`
- `services/data-accessor/`
- `services/portal-configurator/`
- `services/scientific-metadata/`
- `services/oss-aai-service/`
- `services/sharing/`

## Shared code: `packages/`

- `packages/go/` contains Go packages shared by services, including logging, observability, database, and gRPC helpers.
- `packages/protobuf/` contains Protocol Buffers definitions and generated code shared across services.
- `packages/assets/` contains shared assets.
- `packages/scripts/` contains repository scripts.

## Deployment and development

- `cli/` contains the `epos-cli` command-line tool (run as `epos`) for managing deployments. See [Install and Deploy](../installation/index.md).
- `docker/` contains Docker assets for local development and CI.
- `helm/` contains the repository's Helm chart.
- `tests/contract/` contains contract tests.
- `Tiltfile` and the root `Makefile` define local development and repository workflows.

For an overview of how deployed components interact, see [Platform architecture](./architecture.md).
