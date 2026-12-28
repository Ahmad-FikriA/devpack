# devpack

A single-binary Go CLI & TUI for checking and setting up developer tools on a fresh macOS machine.

Built with the Go standard library plus [Charm `huh`](https://github.com/charmbracelet/huh) and [`lipgloss`](https://github.com/charmbracelet/lipgloss) for an interactive terminal UI.

## Screenshots

![devpack Interactive TUI](screenshots/cli-devpack1.png)

![devpack check](screenshots/cli-devpack2.png)

![devpack list](screenshots/cli-devpack3.png)

![devpack install --dry-run](screenshots/cli-devpack4.png)

## Features

- **System check:** detects OS/architecture, Homebrew availability, installed CLI versions, and macOS GUI app bundles (`/Applications/*.app` fallback when a CLI shim isn't on `$PATH`).
- **Curated packs (embedded JSON):** ships with `Setup Git and Essentials`, `Frontend`, `Backend & Go`, and `Containers` baked right into the binary via `//go:embed packs.json`.
- **Custom configs:** override the built-in packs with `--config my-packs.json` without recompiling.
- **Interactive TUI:** arrow-key menu, pack readiness counts, multi-select checkboxes (missing tools pre-selected), and confirmation prompt.
- **Scriptable CLI mode:** run `check`, `list`, or `install [--dry-run] [--yes] <pack>` non-interactively.
- **Smart Homebrew installs:** deduplicates shared packages (e.g., `Node.js` and `npm` share `node`), supports `--cask` GUI apps, streams Homebrew output live, and prints a post-install summary (`installed` / `failed`).

## Build & Install

```bash
go build -o devpack .

# Run locally
./devpack

# Optional: install globally on macOS (Homebrew PATH)
cp ./devpack /opt/homebrew/bin/devpack
```

## Usage

```bash
# Interactive TUI menu
devpack

# Non-interactive CLI commands
devpack check
devpack list
devpack install --dry-run frontend
devpack install --dry-run git          # partial match -> Setup Git and Essentials
devpack install --yes backend

# Use your own pack list without recompiling
devpack --config ./my-packs.json list
```

> Note: with Go's standard `flag` package, place `--dry-run` and `--yes` **before** the pack name.

## Custom `packs.json` Format

```json
[
  {
    "name": "My Stack",
    "tools": [
      {
        "name": "Git",
        "binary": "git",
        "brewPackage": "git",
        "versionArgs": ["--version"]
      },
      {
        "name": "OrbStack",
        "binary": "orbctl",
        "brewPackage": "orbstack",
        "cask": true,
        "appPath": "/Applications/OrbStack.app",
        "versionArgs": ["version"]
      }
    ]
  }
]
```

## Cross-Compiling

```bash
GOOS=darwin GOARCH=arm64 go build -o dist/devpack-darwin-arm64 .
GOOS=darwin GOARCH=amd64 go build -o dist/devpack-darwin-amd64 .
GOOS=linux  GOARCH=amd64 go build -o dist/devpack-linux-amd64 .
GOOS=windows GOARCH=amd64 go build -o dist/devpack-windows-amd64.exe .
```

Automatic package installation currently uses Homebrew on macOS; `check`, `list`, and `--dry-run` work cross-platform.

## Project Layout

```text
├── main.go       # Entrypoint, --config flag, CLI router, interactive menu
├── packs.go      # Embedded packs.json loader and pack lookup
├── packs.json    # Default pack definitions
├── check.go      # OS/Homebrew detection, LookPath + /Applications fallback, versions
├── install.go    # Multi-select picker, deduplication, brew runner, summary card
└── ui.go         # Lipgloss theme, ASCII header, aligned rounded cards
```
