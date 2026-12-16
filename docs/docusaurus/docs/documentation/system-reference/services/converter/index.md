---
title: Converter Service
---

# Converter Service

The Converter Service transforms payloads retrieved from external data services into other formats using plugins. A conversion relation connects a plugin to a distribution and specifies its native input format and converted output format.

## Why the Converter?

Some external services return data in formats that the Platform cannot use for a desired visualization. A converter plugin can transform that data into a supported format without changing the external service. A conversion is not needed when the native response already meets the user's needs.

## Converter Architecture

1. A client requests a distribution through the Orchestrator and selects a conversion relation.
2. The Orchestrator prepares the request using Scientific Metadata and asks Data Accessor to retrieve the native payload.
3. The Orchestrator sends a successful response to Converter, which runs the associated enabled, installed plugin. The plugin reads the payload from standard input and writes converted data to standard output.
4. The Orchestrator returns the converted payload to the client.

Converter exposes a gRPC interface to the Orchestrator; clients use the Orchestrator HTTP API. The service stores plugin and relation records in PostgreSQL and manages plugin installations in its configured plugin directory. It synchronizes registered Git branches at startup and on a schedule; there is no separate converter routine or RabbitMQ in this flow.

## Managing Plugins

Users with `global.converter.manage` can register and synchronize plugins through **Manage -> Conversions** in the Backoffice or through the Orchestrator API. They can associate plugins with distributions in the distribution's **Conversions** section. See [Converter Plugins](./plugins.md) for the plugin interface and registration details.
