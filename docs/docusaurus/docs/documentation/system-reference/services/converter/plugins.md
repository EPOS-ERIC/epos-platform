---
id: plugins
title: Converter Plugins
---

# Converter Plugins

Converter plugins are programs that transform a distribution's native payload into another format. This page explains the current plugin interface and how an administrator can register a plugin and associate it with a distribution.

## Plugin Interface

The Converter runs each plugin as a separate process in its installation directory. The plugin reads the original payload from **standard input** and writes the converted payload to **standard output**. It must exit with status `0` and produce non-empty output; write diagnostics to **standard error**, not standard output, and exit non-zero on failure. Input and output file paths are not passed.

The repository root must contain the entrypoint for the selected runtime:

| Runtime | Required entrypoint | Invocation |
| --- | --- | --- |
| `python` | `plugin.py` | `python plugin.py [arguments...]` |
| `java` | `plugin.jar` | `java -jar plugin.jar [arguments...]` |
| `binary` | `plugin` | `./plugin [arguments...]` |

The binary entrypoint must be executable on the deployment's platform. For Python, Converter creates a virtual environment and installs dependencies from `requirements.txt` if present. Registered arguments are passed as individual command-line arguments; no shell expansion is applied.

For a minimal interface check, this Python entrypoint copies input to output without converting it:

```python
import sys

sys.stdout.buffer.write(sys.stdin.buffer.read())
```

Save it as `plugin.py` and test it locally:

```bash
printf 'example' | python3 plugin.py
```

Converter rejects empty input or output. The default execution timeout is 30 seconds; `EXECUTION_TIMEOUT` and `MAX_PAYLOAD_BYTES` configure the timeout and input/output size limit. Input and output are buffered in memory.

## Register a Plugin

Before we start, prepare a public Git repository containing the required entrypoint on a branch. Plugin management requires `global.converter.manage`. Only register trusted code: plugins run as processes in the Converter environment.

1. In the Backoffice, select **Manage -> Conversions**, then **Add New Plugin**.

   ![Conversion Plugins page with Add New Plugin highlighted](/img/backoffice/converter-plugins-add.png)

2. Enter a **Name**, select the **Runtime**, and provide the **Repository URL** and **Branch**. Add a description and optional **Arguments**; enter one argument per line. The repository URL must not contain credentials.

   ![Register conversion plugin form with required fields and Arguments highlighted](/img/backoffice/converter-plugins-register.png)

3. Select **Register plugin**. The plugin will be enabled by default and Converter will attempt installation. Check **Installed** status before using it: registration can succeed even if installation fails. The service retries synchronization at startup and on its schedule; select **Sync** to retry manually.

Converter tracks a Git branch, not a configurable tag or entrypoint. Changing the repository, branch, or runtime triggers synchronization. The installed commit and status describe the responding Converter instance.

## Associate a Distribution

1. Open a distribution in the Backoffice and expand **Conversions**.

   ![Available example plugin and Associate button highlighted in the distribution Conversions section](/img/backoffice/converter-plugin-associate.png)

2. Under **Available plugins**, select **Associate** or **Add relation** for the plugin. Choose the distribution's native **Input format**, enter a valid **Output MIME type**, and select **Associate plugin** or **Add relation**.

   ![Example association form with input format, output MIME type, and Associate plugin highlighted](/img/backoffice/converter-plugin-associate-form.png)

An eligible conversion must use an enabled, installed plugin. If no plugins appear under **Available plugins**, register one first.

## Troubleshooting

If a plugin is **Not installed**, check its public repository, branch, runtime entrypoint, and Converter logs, then retry **Sync**. If execution fails, check the plugin's exit status, standard error, output size, and timeout. Changing or removing a plugin can affect its associated conversions; removing a plugin also deletes its relations and local installation.
