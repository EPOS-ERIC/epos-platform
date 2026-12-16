---
title: Install and Deploy
---

# Install and Deploy EPOS Platform

The EPOS CLI (`epos-cli`) is the primary way to deploy, configure, and manage EPOS Platform environments.

![EPOS CLI TUI](/img/tui-details.png)

## Requirements

- **Docker deployments:** Docker Engine and Docker Compose support, with Docker running.
- **Kubernetes deployments:** `kubectl` installed and configured for the target cluster. Helm is embedded in the CLI; you do not need to install Helm separately.

## Core Concepts

### Environments

An environment is an isolated EPOS Platform instance identified by a name (for example `my-epos-platform`).

- For Docker, the CLI tracks environments in local SQLite state.
- For K8s, the CLI discovers environments from Helm releases in your cluster/context.

### Config-First Workflow

Use this workflow when you want to customize an environment before deployment:

```bash
# 1) Export default templates
epos-cli docker export ./my-config
epos-cli k8s export ./my-config

# 2) Edit generated files
# - ./my-config/docker-config.yaml
# - ./my-config/k8s-config.yaml

# 3) Render files locally for review (optional)
epos-cli docker render my-docker --config ./my-config/docker-config.yaml --output ./rendered/docker
epos-cli k8s render my-k8s --config ./my-config/k8s-config.yaml --output ./rendered/k8s

# 4) Deploy using your config
epos-cli docker deploy my-docker --config ./my-config/docker-config.yaml
epos-cli k8s deploy my-k8s --config ./my-config/k8s-config.yaml

# 5) Inspect currently applied config
epos-cli docker get my-docker --output ./applied-docker-config.yaml
epos-cli k8s get my-k8s --output ./applied-k8s-config.yaml
```

## Getting Help

The CLI has built-in help for every command:

```bash
epos-cli              # Launch interactive TUI
epos-cli --help       # Root help
epos-cli docker --help
epos-cli k8s --help
epos-cli init-config --help
epos-cli update --help
```

For TUI-specific behavior and keyboard navigation, see [Terminal User Interface (TUI)](./tui.md).

## Installation

### Installation Script (Linux/macOS)

The installer supports macOS on Intel or Apple silicon and Linux on `amd64`. Linux `arm64` is not currently supported. It installs `epos-cli` in `/usr/local/bin` when writable; otherwise it uses `~/.local/bin` and prints PATH setup instructions if needed.

```bash
curl -fsSL https://raw.githubusercontent.com/EPOS-ERIC/epos-platform/main/cli/install.sh | bash
```

:::caution

Inspect scripts before running them. You can review the installer source code [here](https://github.com/EPOS-ERIC/epos-platform/blob/main/cli/install.sh).

:::

### Pre-built Binaries (Windows, Linux, macOS)

Release binaries are available for Linux `amd64`, macOS `amd64` and `arm64`, and Windows `amd64`. Linux `arm64` has no release binary.

1. Download the binary for your platform from the [releases page](https://github.com/EPOS-ERIC/epos-platform/releases).
2. On Linux or macOS, rename it to `epos-cli`, make it executable, and place it in your `PATH`:

   ```shell
   mv epos-cli-{your-os}-{your-arch} epos-cli
   chmod +x epos-cli
   sudo install -m 755 epos-cli /usr/local/bin/epos-cli
   ```

3. On Windows, rename `epos-cli-windows-amd64.exe` to `epos-cli.exe` and place it in a folder included in your `Path` environment variable.

### Build from Source

If you have Go `1.27.4` or later installed:

```shell
git clone https://github.com/EPOS-ERIC/epos-platform.git
cd epos-platform/cli
go build -o epos-cli .
sudo install -m 755 epos-cli /usr/local/bin/epos-cli
```

## Verify Installation

```bash
epos-cli --version
```

## Updating the CLI

```bash
epos-cli update
```

The updater prompts before major upgrades and links to release notes.

## Next Steps

- [Managing Docker Deployments](./docker.md)
- [Managing Kubernetes Deployments](./kubernetes.md)
- [Terminal User Interface (TUI)](./tui.md)
- [Troubleshooting](./troubleshooting.md)

## Reporting Issues

If you encounter issues, open an issue on GitHub:

[**Open an Issue on GitHub**](https://github.com/EPOS-ERIC/epos-platform/issues)
