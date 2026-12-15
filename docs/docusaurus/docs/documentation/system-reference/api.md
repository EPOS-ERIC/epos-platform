---
title: API reference
---

# API reference

Each EPOS Platform deployment provides an interactive API reference through its API Orchestrator. Use the URL for the deployment you are working with.

Open the API reference at:

```text
<your deployment API URL>/api/v1/ui
```

For a local Quickstart deployment, the default address is `http://localhost:33000/api/v1/ui`. If the CLI printed a different API URL, use that address instead.

For a deployment behind a reverse proxy, use the public domain and route configured by its administrator. For example, `https://your-domain.com/api/v1/ui`.

The interactive page lists the operations exposed by that deployment and their request and response details. Available operations can vary between platform versions and deployments.

The repository's [OpenAPI specification](https://github.com/EPOS-ERIC/epos-platform/blob/main/services/orchestrator/docs/openapi.yaml) documents the Orchestrator API contract.
