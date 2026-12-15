---
title: Architecture
---

import useBaseUrl from '@docusaurus/useBaseUrl';

# EPOS Platform Architecture

The EPOS Platform uses separate applications and services to manage metadata, discover resources, and access data from external providers. The API Orchestrator is the entry point for the Portal, Backoffice, and other API clients.

<a href={useBaseUrl('/img/refactoring-architecture.svg')}>
  <img src={useBaseUrl('/img/refactoring-architecture.svg')} alt="EPOS Platform architecture: clients, external services, API Orchestrator, backend services, and observability" />
</a>

The diagram presents the broader architecture. The current repository does not contain standalone Semantic Aggregator or Computational Access services; external integrations depend on the deployment.

## Core Components Overview

* **Portal and Backoffice:** The Portal lets users discover and access resources. The Backoffice supports metadata editing, review, publication, and access management.
* **API Orchestrator:** Exposes the HTTP API, authenticates requests, and coordinates backend services. Backend services use gRPC interfaces.
* **[Scientific Metadata](./services/scientific-metadata.md):** Manages catalogue metadata, resource versions, publication workflows, groups, and permissions.
* **Data Accessor:** Retrieves data from external services and manages retrievals.
* **[Converter](./services/converter/index.md):** Uses plugins to convert retrieved payloads for supported outputs and visualizations.
* **Portal Configurator:** Manages portal configurations.
* **Observability:** OpenTelemetry instrumentation provides metrics, traces, and logs for monitoring and troubleshooting.

## External Services

* **AAI:** Provides authentication. The open-source distribution includes a simple OSS AAI service for development; it is not production-ready.
* **[Mailgun](https://www.mailgun.com/):** An optional external email provider. Enabling it requires a Mailgun API key and configuration.
* **ICS-D:** ICS-D services and related processing functionality are not yet implemented and will be introduced in a future version.
* **External Data Services:** Services operated by external providers that the Platform accesses to retrieve data.

## Key Architectural Principles

* **Service boundaries:** Each backend service owns its responsibilities and data; applications access backend APIs through the Orchestrator.
* **Extensibility:** Converter plugins support additional data formats and visualizations.
* **Interoperability:** Metadata and data services use standards such as EPOS-DCAT-AP and OGC where applicable.
