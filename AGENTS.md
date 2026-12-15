# Repository Guidance

## Scope And Delegation

- Rules apply repo-wide.
- Module `AGENTS.md` may add stricter rules, never relax these.
- Follow module `AGENTS.md` for architecture/workflows. Load matching skill for specialized Go, SQLC, frontend or docs.
- Don't duplicate skill guidance in `AGENTS.md`.

## Repository Structure

- `apps/`: frontend apps.
- `services/`: backend services.
- `packages/`: shared libraries, scripts, assets.
- `cli/`: repo CLI tools.
- `docker/`: local dev assets.
- `helm/`: deployment charts/values.
- Keep service code/infrastructure in owning module; put shared code in `packages/`.
- Orchestrator is only supported app client for downstream APIs. Route app access through Orchestrator; don't add direct clients elsewhere.

## Change Rules

- Keep changes small, scoped, incremental; preserve behavior unless requested.
- Extend matching existing code; avoid speculative refactors.
- Handle errors explicitly; don't ignore or hide failures with untyped workarounds.
- Get approval before adding runtime, build, or test dependencies.
- Never commit, discard, or rewrite work without explicit approval. Don't alter unrelated changes.
- Never expose credentials, tokens, private keys, or sensitive local data in source, logs, commits, or responses.

## Workflow And Integration

- Use module Makefiles/guidance for build, format, lint, test.
- Use root Makefile for cross-repo work; inspect targets first.
- When changing apps/services, inspect affected root Makefile, `Tiltfile`, Docker Compose, Helm, workflows, docs, shared-asset wiring. Report required follow-up.
- Before GitHub workflow changes, inspect related workflows and get approval. Don't edit workflows without approval.
- Test tsack with `make test-integration` against local dev deployment. Set `TESTS` to select test files.

## Local Development

- `Tiltfile` and referenced Docker Compose define local stack.
- Expect user to run `tilt up`; existing dev workflow should reflect code changes automatically.
- Use configured `playwright` MCP to debug local browser behavior. Use `localhost` URLs for host services.
- For local auth tests, use local test admin user email: "admin@admin.org" password: "adminadmin".
- Agents may inspect container logs, run container commands, and read/edit local dev DB tables when needed.
- Local dev data/containers are volatile, not persistent or production data.
- Use `make get-dev-token` for local Tilt admin token.
- Ask before cleaning/deleting local environment. Cleanup requires stopping Tilt, running clean operation, restarting Tilt; never do this autonomously.

## Observability

- Use configured Grafana MCP for observability evidence. Inspect telemetry before guessing runtime behavior.
- Treat local Grafana data as volatile local diagnostics.
- Local datasource UIDs:
  - `prometheus` (`Prometheus`): metrics, default datasource.
  - `loki` (`Loki`): logs.
  - `tempo` (`Tempo`): traces/spans.
  - `pyroscope` (`Pyroscope`): profiles.
- Discover metric names, labels, and log labels before targeted queries. Use precise time ranges/service labels; correlate logs, traces, metrics when possible.
- Datasource availability/provisioning is runtime config. Verify via Grafana if documented datasource unavailable.

## Documentation And Guidance

- Keep user/developer docs aligned with behavior/workflows. Update relevant README, API spec, changelog, or docs when needed.
- For behavior or workflow changes, check `docs/docusaurus/` for affected documentation and update it in the same change.
- Keep affected `AGENTS.md` aligned with current structure/workflows. Remove guidance duplicated by available skill.
