---
title: Managing Kubernetes Deployments
---

import RemoteCodeBlock from '@site/src/components/RemoteCodeBlock';

# Managing Kubernetes Deployments

This guide covers the `epos-cli k8s` commands for deploying and managing EPOS on Kubernetes.

Kubernetes deployments use an embedded [Helm](https://helm.sh/) chart and YAML configuration. Cluster commands use the current `kubectl` context unless you pass `--context`; `epos-cli k8s list` checks all configured contexts by default.

## Prerequisites

- A running Kubernetes cluster
- `kubectl` installed and configured
- Permission to create and manage namespaces, workloads, services, ingresses, and persistent volume claims
- A default `StorageClass` that can provision `ReadWriteOnce` persistent volume claims
- An ingress controller using class `nginx` (the embedded chart uses this class)

:::info

You do **not** need to install Helm CLI separately. Helm logic is embedded in the `epos-cli` CLI.

:::

## Common Workflow

### 1. Deploy a New Environment

```bash
epos-cli k8s deploy my-kube-platform
```

`k8s deploy` creates a namespace named after the environment and installs the embedded chart. Use it for a new environment. Render manifests first with `k8s render` if you want to review the resources before deployment; update an existing environment with `k8s update`.

Useful options:

- `--config <path>`: use a complete custom `k8s-config.yaml`
- `--context <name>`: select the Kubernetes context (defaults to the current context)
- `--timeout <duration>`: set operation timeout (default: `5m`)

### 2. List Environments

```bash
epos-cli k8s list
```

`k8s list` discovers EPOS environments and shows each environment's context and endpoint URLs.

By default, it checks all available `kubectl` contexts. Use `--context <name>` to check only one.

### 3. Update an Environment

```bash
epos-cli k8s update my-kube-platform
```

Without `--config`, `k8s update` reuses the environment's applied config. Pass a complete config file to apply changes. Use `k8s deploy` for a new environment.

Useful options:

- `--config <path>`: apply a complete YAML config
- `--context <name>`: select the Kubernetes context
- `--timeout <duration>`: set operation timeout (default: `5m`)
- `--force` (`-f`): delete and reinstall the environment

:::danger[Use `--force` with care]

Force update deletes the entire namespace before reinstalling, including unrelated resources and persistent volume claims. It does not prompt for confirmation; AAI data may be lost. Backing storage may be deleted or retained according to the storage reclaim policy.

:::

If deployment or update fails after changing resources, the CLI and TUI ask whether to recover or keep the current, potentially inconsistent state. Recovery uninstalls a failed deployment or rolls a normal update back to its previous Helm revision. After a forced update, recovery uninstalls the failed replacement; it does not restore deleted data. Failed-install recovery leaves the namespace in place.

Use `--recover-on-failure` on `k8s deploy` or `k8s update` to accept failure recovery automatically. Without an interactive terminal or this flag, the CLI keeps the current state and exits with an error.

### 4. Delete an Environment

```bash
epos-cli k8s delete my-kube-platform
```

`k8s delete` uninstalls the Helm release and deletes the environment namespace. You can pass multiple environment names. Check names and contexts with `k8s list` first.

:::warning

`delete` removes the entire namespace, including unrelated resources and persistent volume claims. Backing storage may be deleted or retained according to the storage reclaim policy. The command prompts for confirmation by default.

:::

Use `--force` (`-f`) to skip confirmation. `--context <name>` selects the Kubernetes context; `--timeout <duration>` sets the operation timeout (default: `5m`).

## Config-First Workflow

### 1. Export the Default K8s Template

```bash
epos-cli k8s export ./my-k8s-config
```

`k8s export` writes a complete `k8s-config.yaml` with generated credentials to the target directory. Use it as the starting point for customization. Exporting again replaces the existing file. Config files are not merged with defaults; pass the full exported file to `--config`. Keep credentials private and do not commit them.

This creates `./my-k8s-config/k8s-config.yaml`.

Default template: see [Default K8s Config](#default-k8s-config).

The defaults use `localhost` for the domain and ingress host. For a remotely accessible deployment, set these values to the host name routed to your `nginx` ingress controller, and configure TLS as needed.

### 2. Render Manifests Locally

```bash
epos-cli k8s render my-kube-platform --config ./my-k8s-config/k8s-config.yaml --output ./rendered-k8s
```

`k8s render` generates manifests locally without deploying to a cluster. If `--output` is omitted, files are written to the current directory and can overwrite existing files. If you set `--output`, choose a directory that does not already exist. Review the manifests, then apply the same config with `k8s deploy --config` or `k8s update --config`.

### 3. Deploy or Update with Config

```bash
epos-cli k8s deploy my-kube-platform --config ./my-k8s-config/k8s-config.yaml
epos-cli k8s update my-kube-platform --config ./my-k8s-config/k8s-config.yaml
```

These commands apply the full config during creation (`deploy`) or modification (`update`). To modify an existing environment, start from `k8s get`, edit the resulting config, and apply it with `--config`. Protect config files because they contain environment credentials.

### 4. Inspect Applied Config

```bash
epos-cli k8s get my-kube-platform --output ./applied-k8s-config.yaml
```

`k8s get` prints the applied config as YAML or writes it to the path passed with `--output`. Use it as a baseline for updates. The output contains environment credentials; store it securely and keep it out of source control.

If `--output` is omitted, YAML is printed to stdout.

## Default K8s Config

<RemoteCodeBlock url="https://raw.githubusercontent.com/EPOS-ERIC/epos-platform/refs/heads/main/cli/pkg/k8s/config/helm/values.yaml" language="yaml" />
