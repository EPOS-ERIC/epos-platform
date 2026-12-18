---
title: Managing Docker Deployments
---

import RemoteCodeBlock from '@site/src/components/RemoteCodeBlock';

# Managing Docker Deployments

This guide covers the `epos-cli docker` commands for deploying and managing EPOS locally with Docker Compose.

Docker deployments use YAML configuration rendered as [Docker Compose](https://docs.docker.com/compose/) runtime files. Install Docker Engine with the Compose plugin and start Docker before running these commands.

Caddy exposes the deployment over HTTP or HTTPS. By default, the Platform is at `http://localhost:32000/`, Backoffice at `/backoffice/`, the API at `/v1/`, and the API reference at `/scalar/`. Managed AAI uses `/aai/`; managed Grafana, when enabled, uses `/grafana/`.

## Common Workflow

### 1. Deploy a New Environment

```bash
epos-cli docker deploy my-epos-platform
```

`docker deploy` creates a new Docker Compose EPOS environment from the embedded defaults or a file passed with `--config`. Use it for first-time creation of a new environment. If you want to inspect generated runtime files first, run `docker render` (optionally providing a custom config file); if the environment already exists, use `docker update` instead.

The CLI pulls images that are not already local. Use `--update-images` (`-u`) to pull images even when a local copy exists.

### 2. List Environments

```bash
epos-cli docker list
```

`docker list` shows Docker environments tracked in the CLI's local database, with GUI, API, Backoffice, and (when enabled) Grafana URLs.

### 3. Update an Environment

```bash
epos-cli docker update my-epos-platform
```

Without `--config`, `docker update` reuses the environment's applied configuration. Pass a full configuration file to change settings. Use `docker deploy` for a new environment.

Useful options:

- `--config <path>`: apply a custom YAML config
- `--update-images` (`-u`): pull images before starting
- `--force` (`-f`): remove and recreate containers and volumes; prompts for confirmation

`--force` removes managed volumes and can permanently delete environment data. Use it only when you intend to reset those volumes.

Use `--recover-on-failure` on `docker deploy` or `docker update` to accept failure recovery automatically.

### 4. Clean Environment Data

```bash
epos-cli docker clean my-epos-platform
```

`docker clean` removes managed Scientific Metadata, Data Accessor, Portal Configurator, and telemetry volumes, clears tracked ingested-file records, and restarts the environment. It preserves the Converter database, AAI data, and external resources. Use it to reset managed data without deleting the deployment.

:::warning

`clean` permanently deletes the managed data listed above. The command prompts for confirmation by default.

:::

Use `--force` (`-f`) to skip confirmation.

### 5. Delete an Environment

```bash
epos-cli docker delete my-epos-platform
```

`docker delete` stops and removes the environment's containers, managed volumes, and CLI tracking records. You can pass multiple environment names to delete more than one. Check names with `docker list` first; use `docker clean` if you want to keep the deployment.

:::warning

`delete` permanently removes containers, managed volumes, and tracked metadata. Docker external resources are not removed.

:::

Use `--force` (`-f`) to skip confirmation.

## Config-First Workflow

### 1. Export the Default Docker Template

```bash
epos-cli docker export ./my-docker-config
```

`docker export` writes a complete `docker-config.yaml` with generated credentials to the target directory. Use this file as the starting point for customization. Exporting again replaces the existing file. Config files are not merged with defaults; pass the full exported file to `--config`. Keep credentials private and do not commit them.

This creates `./my-docker-config/docker-config.yaml`.

### 2. Edit `docker-config.yaml`

Default template: see [Default Docker Config](#default-docker-config).

For automatic HTTPS, point your public domain to the Docker host and allow inbound TCP ports 80 and 443. Set:

```yaml
domain: "platform.example.org"
tls:
  kind: "automatic"
port: 0
listen_port: 0
```

Caddy obtains and renews publicly trusted certificates and redirects HTTP to HTTPS.

For an existing certificate and private key, use custom TLS:

```yaml
domain: "platform.example.org"
tls:
  kind: "custom"
  cert_file: "/etc/epos/tls/fullchain.pem"
  key_file: "/etc/epos/tls/privkey.pem"
port: 0
listen_port: 0
```

Provide absolute paths to PEM files on the Docker host. The certificate file must include the certificate chain and match the configured domain and private key. Docker must be able to mount both files, and Caddy must be able to read them. Protect the private key with appropriate permissions. Caddy mounts both files read-only. Custom TLS exposes HTTPS only; it does not bind host port 80 or redirect HTTP.

Renewal is not automatic. After replacing the files, recreate Caddy so it picks up replacements even when renewal changes the files' inodes. Render the currently applied configuration into a new directory, then run Compose with the deployment name:

```bash
epos-cli docker get my-epos-platform --output ./applied-docker-config.yaml
epos-cli docker render my-epos-platform --config ./applied-docker-config.yaml --output ./rendered-docker
docker compose -p my-epos-platform --env-file ./rendered-docker/.env -f ./rendered-docker/docker-compose.yaml up -d --force-recreate --no-deps caddy
```

Keep the exported config and rendered `.env` private: they contain credentials. Do not use `docker update --force` for renewal; it removes managed volumes.

For an existing HTTPS reverse proxy, use `tls.kind: "external"` and set `listen_port` to the host port the proxy reaches over HTTP, such as `32000`. Set `port` to the public HTTPS port, or leave it at `0` for 443. Restrict access to `listen_port` with a firewall: the upstream proxy is responsible for HTTPS.

Use `tls.kind: "disabled"` for HTTP. In all modes, `port: 0` selects the protocol's standard public port, and `listen_port: 0` uses the public port for Caddy. An explicit `port` changes generated URLs; an explicit `listen_port` changes the Docker host listener. Automatic HTTPS always also binds host port 80 for validation and redirects.

### 3. Render Runtime Files (optional)

```bash
epos-cli docker render my-epos-platform --config ./my-docker-config/docker-config.yaml --output ./rendered-docker
```

`docker render` generates `.env` and `docker-compose.yaml` locally without deploying anything. If `--output` is omitted, files are written to the current directory and can overwrite files with the same names. If you set `--output`, choose a directory that does not already exist. Review the rendered files, then use the same config with `docker deploy --config` or `docker update --config`.

### 4. Deploy or Update with Config

```bash
epos-cli docker deploy my-epos-platform --config ./my-docker-config/docker-config.yaml
epos-cli docker update my-epos-platform --config ./my-docker-config/docker-config.yaml
```

These commands apply the full config during creation (`deploy`) or modification (`update`). To modify an existing environment, start from `docker get`, edit the resulting config, and apply it with `--config`. Protect config files because they contain environment credentials.

### 5. Inspect Applied Config

```bash
epos-cli docker get my-epos-platform --output ./applied-docker-config.yaml
```

`docker get` prints the applied config as YAML or writes it to the path passed with `--output`. Use it as a baseline for updates. The output contains environment credentials; store it securely and keep it out of source control.

If `--output` is omitted, YAML is printed to stdout.

:::info

Docker commands use YAML configuration. Use `--config` to pass a complete config file.

:::

## Default Docker Config

<RemoteCodeBlock url="https://raw.githubusercontent.com/EPOS-ERIC/epos-platform/refs/heads/main/cli/pkg/docker/config/default.yaml" language="yaml" />
