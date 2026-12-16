---
title: Terminal User Interface (TUI)
---

# Terminal User Interface (TUI)

The EPOS CLI includes an interactive Terminal User Interface (TUI) built with `tview`. Use it to deploy and manage Docker and Kubernetes environments without memorizing command syntax.

## Launching the TUI

Run the CLI without arguments to launch the TUI:

```bash
epos-cli
```

Press `q` or `Ctrl+C` to exit.

On the home screen or in the embedded file picker, press `?` to open contextual keyboard help. This shortcut is not available while editing text fields.

## Navigation

Mouse navigation is supported. You can also use the keyboard:

- **Arrow keys**: Move through environment lists and details.
- **Tab / Shift+Tab**: Switch between Docker and Kubernetes lists, cycle through detail actions, or move between form fields.
- **Enter**: Open the selection, activate an action, or confirm.
- **Esc**: Go back or cancel the current form.
- **Ctrl+C**: Exit TUI

## Custom Configuration

You can customize TUI behavior with a user config file.

Create the default config file with:

```bash
epos-cli init-config
```

This command replaces an existing config file with defaults. Back it up first if you have customized settings. The file location is platform-specific:

| Platform | Path                                             |
| -------- | ------------------------------------------------ |
| macOS    | `$HOME/.config/epos-cli.yaml`                    |
| Linux    | `${XDG_CONFIG_HOME:-$HOME/.config}/epos-cli.yaml` |
| Windows  | `%APPDATA%\epos-cli.yaml`                        |

### Configuration Options

```yaml
tui:
  # File picker mode: "native" (system dialog) or "tui" (embedded)
  filePickerMode: "native"

  # Commands for opening URLs, directories, and files
  openURLCommand: "open" # macOS: "open", Linux: "xdg-open", Windows: "cmd /c start %s"
  openDirectoryCommand: "open" # macOS: "open", Linux: "xdg-open", Windows: "explorer"
  openFileCommand: "open" # macOS: "open", Linux: "xdg-open", Windows: "explorer"
```

### Example Custom Configuration

If you use `yazi` and `neovim` on Linux:

```yaml
tui:
  filePickerMode: "tui"
  openURLCommand: "xdg-open"
  openDirectoryCommand: "yazi"
  openFileCommand: "nvim"
```

:::tip

The TUI file picker has two modes:

- **native**: Opens a system file dialog for files or directories. If the dialog fails, the CLI falls back to its embedded picker.
- **tui**: Opens an embedded file browser within the terminal.

Use `tui` for headless environments or when you prefer to stay in the terminal.

:::

:::caution

The configuration file uses YAML. A missing file uses defaults. Invalid settings are logged and defaults are used; malformed YAML prevents the TUI from starting until you fix or remove the file.

:::
