---
title: Troubleshooting
---

# Troubleshooting

This page covers common issues with the EPOS CLI and environment management.

## CLI Basics

### TUI vs CLI Commands

- Run `epos-cli` to launch the interactive TUI
- Run `epos-cli --help` to see CLI syntax
- Press `Esc` or `Ctrl+C` to exit the TUI

### `update` vs `docker update` vs `k8s update`

- `epos-cli update`: updates the CLI binary itself
- `epos-cli docker update <env-name>`: updates a Docker environment
- `epos-cli k8s update <env-name>`: updates a K8s environment

## Command and Flag Changes in v2

### Old Syntax No Longer Works

- **Issue:** commands like `epos-cli kubernetes ...` fail.
- **Solution:** use `epos-cli k8s ...`.

### Deprecated Flags No Longer Work

- **Issue:** flags such as `--env-file`, `--compose-file`, `--manifests-dir`, `--secure`, or `--host` are rejected.
- **Solution:** use config files with `--config`:
  - Docker: `docker-config.yaml`
  - K8s: `k8s-config.yaml`

## Runtime and Environment Issues

### Docker or kubectl Not Found

- **Issue:** the CLI cannot run Docker or K8s operations.
- **Solution:** ensure Docker is installed/running for Docker commands, and `kubectl` is installed/configured for K8s commands.

### Wrong K8s Context

- **Issue:** K8s commands target the wrong cluster or return no environments.
- **Solution:** check current context with `kubectl config current-context`, or pass `--context <name>` explicitly.

### Environment Already Exists

- **Issue:** deploy fails because name is already used.
- **Solution:** choose another environment name or delete the existing environment first.

### Environment Not Found

- **Issue:** update/clean/delete reports missing environment.
- **Solution:**
  - First, list available environments to confirm the exact environment name:
    - Docker: `epos-cli docker list`
    - K8s: `epos-cli k8s list` (or `epos-cli k8s list --context <name>`)
  - Docker: run commands as the same user profile used to create the environment
  - K8s: verify cluster context and release name

## Reporting Issues

If the problem persists, open a GitHub issue with:

- CLI version (`epos-cli --version`)
- Full command used
- Full error output
- OS and runtime details (Docker/K8s context)

[**Open an Issue on GitHub**](https://github.com/EPOS-ERIC/epos-platform/issues)
