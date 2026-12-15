---
title: Services Overview
---

# EPOS Platform Services Overview

The EPOS Platform uses separate services for its API, catalogue, data access, conversion, and portal configuration. The Portal, Backoffice, and other clients access backend functionality through the Orchestrator. See [Architecture](../architecture.md) for how the components fit together.

## Core Services

### API Orchestrator

The Orchestrator exposes the HTTP API, authenticates requests, and coordinates backend services. For example, a data request can involve Scientific Metadata to prepare the request, Data Accessor to retrieve the data, and Converter when a conversion is requested.

### [Scientific Metadata](./scientific-metadata.md)

Scientific Metadata manages the catalogue, including datasets, distributions, software, organizations, and categories. It also manages resource versions and publication workflows, group memberships, and permissions.

### Data Accessor

Data Accessor retrieves data from external services using requests prepared from catalogue metadata. It also manages retrievals.

### Converter

Converter manages and runs plugins that transform retrieved payloads into supported output formats. The Orchestrator invokes it when a request requires conversion.

### Portal Configurator

Portal Configurator stores and manages portal configurations, including official and user configurations.

## Authentication and external services

An AAI provider handles authentication. The open-source distribution includes a simple OSS AAI service for development; it is not production-ready. External data services provide the data accessed by the Platform, and optional [Mailgun](https://www.mailgun.com/) integration provides email delivery when configured with an API key. ICS-D services and related processing functionality are planned for a future version.
