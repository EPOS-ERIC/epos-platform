---
name: epos-create-plugin
description: Create, migrate, or troubleshoot EPOS converter plugins in Go, Java, or Python. Use for plugin repository structure, runtime entrypoints, build artifacts, stdin/stdout conversion, catalogue registration, and compatibility with the current converter.
---

# Create EPOS converter plugins

## Workflow

1. Establish input/output formats, representative data, conversion rules, language, target repository. Ask for missing requirements; never invent mappings. Inspect existing code and tests before changing plugin.
2. Use converter contract below; converter repository access not required. Older plugins may use input/output file arguments; adapt conversion logic, not obsolete process interface.
3. Start with this skill's `assets/go/`, `assets/java/`, or `assets/python/` directory. Examples implement identity conversion; replace with requested conversion and add representative test. Adapt module names and build settings to target repository. Add `assets/gitignore` patterns to plugin repository's root `.gitignore`; preserve existing rules. Unignore required source or configuration files matching patterns.
4. Write or update plugin repository's `README.md` as below. Copy this skill's `assets/LICENSE` to plugin repository root as `LICENSE`; identify plugin as `AGPL-3.0-or-later`. Preserve copyright notices; check third-party license compatibility.
5. Test conversion and built entrypoint with redirected stdin and stdout. Check invalid input exits nonzero, diagnostics stay off stdout, output matches known expected result. Build native artifacts for Linux/amd64; verify Java and native dependency compatibility in that environment.
6. Explain how to publish required entrypoint and register plugin. Do not commit, push, register, or change dependencies without required user approval.

## Plugin README

Describe conversion logic. Omit build instructions, run commands or examples, and shared stdin/stdout interface. Document:

- Purpose, input/output formats, relevant schemas or examples.
- Input-to-output field mappings, omitted fields, relevant defaults.
- Computations, transformations, units, filtering, result-affecting assumptions.
- Missing, invalid, unsupported data handling and meaningful limitations.

Base descriptions on implemented behavior and verified requirements. Never invent mappings or calculations; ask when unclear. For every plugin code update, review and update README to reflect current implementation, even without explicit documentation request.

## Converter contract

- Register accessible Git repository URL without embedded credentials, branch, runtime (`binary`, `java`, or `python`), optional arguments. Converter clones branch; root entrypoint must be **regular file**, not symlink.
- Go: runtime `binary`, executable root file `plugin`, Linux/amd64 build; example uses static binary. Java: `plugin.jar`, run with `java -jar plugin.jar`; supply executable manifest and runtime dependencies. Converter image has Java 21. Python: `plugin.py` in virtual environment; root `requirements.txt`, if present, installed during sync. Native dependencies must support Linux/amd64.
- Converter does not build Go or Java. Cloned branch must contain built root artifact and runtime support files. Do not assume Git LFS or build tools available during sync.
- Read stdin bytes until EOF; write only converted bytes to stdout. Send diagnostics to stderr; exit nonzero on failure; never return empty successful output. Configured arguments pass as individual process arguments; do not assume file paths or shell expansion. Working directory: cloned repository root.
- Input and output each default to 1 GiB limit; execution defaults to 30 seconds, cancelled on timeout. Limits configurable. Converter buffers input and output; avoid unnecessary copies for large payloads.
- Plugin must be installed, enabled, linked to requested distribution via conversion relation. Initial sync failures logged even if record creation succeeds; verify installation status. Sync validates entrypoint presence and binary executability.

Contract above suffices for normal plugin work. For suspected contract change or version-specific incompatibility, consult converter source at [https://github.com/EPOS-ERIC/epos-platform/tree/main/services/converte](https://github.com/EPOS-ERIC/epos-platform/tree/main/services/converter).

## Example checks

Run in copied example directory after adapting conversion. Replace sample data and expected output with real fixtures.

```sh
# Go
make test build
printf 'sample' | ./plugin > output

# Java
make test build
printf 'sample' | java -jar plugin.jar > output

# Python
python3 -m unittest
printf 'sample' | python3 plugin.py > output
```

Go example's cross-compiled binary requires compatible Linux/amd64 host or container; cannot run on macOS or different architecture.
