# macronx-wtfutil-module

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![wtfutil](https://img.shields.io/badge/wtfutil-module-blueviolet?style=flat)](https://github.com/wtfutil/wtf)
[![Go Report Card](https://goreportcard.com/badge/github.com/leonid/macronx-wtfutil-module)](https://goreportcard.com/report/github.com/leonid/macronx-wtfutil-module)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**Real-time Macronx inbox triage counts (`Unprocessed`, `Processed`, and `Archived`) right inside your [`wtfutil`](https://github.com/wtfutil/wtf) terminal dashboard.**

Keep tabs on your Macronx inbox at a glance without leaving your terminal—featuring color-coded status counts, YAML + environment variable configuration, and one-keystroke manual refresh (`r`).

## Preview

```text
┌─ Macronx ───────────────────────┐
│                                 │
│  Unprocessed:  12               │
│  Processed:    48               │
│  Archived:     134              │
│                                 │
└─────────────────────────────────┘
```

## Features

- **Real-time inbox triage**: Fetches `GET /api/v1/inboxes` and buckets items into **Unprocessed**, **Processed**, and **Archived**.
- **Flexible configuration**: Configure `apiURL` and `apiToken` in `~/.config/wtf/config.yml` or fall back to `MACRONX_API_URL` and `MACRONX_API_TOKEN` environment variables.
- **Resilient & responsive**: 10-second HTTP timeout with clear in-widget error reporting if the API is unreachable.
- **Keyboard-first**: Press `r` while the widget is focused to trigger an immediate manual refresh.

## Architecture

The module is cleanly structured under `modules/macronx/`:

| File | Responsibility |
| --- | --- |
| `client.go` | Sends `GET <apiURL>/api/v1/inboxes` with `Authorization: Bearer <apiToken>` and `Accept: application/json` (10s timeout). Decodes the JSON array and tallies items into **Archived** (`archived: true`), **Processed** (`processed: true` and not archived), and **Unprocessed** (all others). |
| `settings.go` | Loads `apiURL` and `apiToken` from `~/.config/wtf/config.yml`, falling back to `MACRONX_API_URL` and `MACRONX_API_TOKEN` if unset in YAML. |
| `widget.go` | Renders a `wtfutil` `TextWidget` (default title `Macronx`) with color-coded counts or an error message, and binds `r` for manual refresh. |

## Installation

### Prerequisites

- Go toolchain installed
- A local clone of [`wtfutil`](https://github.com/wtfutil/wtf)

### Option A: Automated Install Script

Use `scripts/install-into-wtfutil.sh` to sync the module into your local `wtfutil` checkout, run tests, and install the `wtf` binary:

1. **Register the module in `wtfutil`** (one-time setup):
   Ensure `"github.com/wtfutil/wtf/modules/macronx"` is imported and registered in `<wtfutil>/app/widget_maker.go`.
2. **Run the install script**:
   ```bash
   ./scripts/install-into-wtfutil.sh /path/to/wtfutil
   ```
   *(If omitted, the path defaults to `/Users/leonid/src/wtfutil`.)*

   The script copies `modules/macronx/*.go` into `<wtfutil>/modules/macronx/`, verifies `app/widget_maker.go` registration, runs `go test ./modules/macronx/...`, and installs `wtf` to `$GOBIN/wtf` (or `$(go env GOPATH)/bin/wtf`).

### Option B: Manual Installation

1. Copy `modules/macronx/` into your `wtfutil` repository under `modules/macronx/`.
2. Register the `macronx` module in `wtfutil`'s module registry (`app/widget_maker.go`).
3. From your `wtfutil` directory, run tests and install:
   ```bash
   go test ./modules/macronx/...
   go install .
   ```

## Configuration

### Environment Variables

- `MACRONX_API_URL` — Base URL of your Macronx instance (e.g. `https://macronx.example.com`)
- `MACRONX_API_TOKEN` — Bearer token for API authentication

Alternatively, you can set `apiURL` and `apiToken` directly under `wtf.mods.macronx` in `~/.config/wtf/config.yml`.

### `wtfutil` Config (`~/.config/wtf/config.yml`)

```yaml
wtf:
  mods:
    macronx:
      enabled: true
      position:
        top: 0
        left: 0
        height: 1
        width: 1
      refreshInterval: 60
      # Optional: override environment variables
      # apiURL: https://macronx.example.com
      # apiToken: your-token
```

Press `r` while the widget is focused to refresh manually.

## Development

Run the module unit tests in this repository:

```bash
go test ./...
```

## Contributing

Contributions are welcome! To contribute:

1. Fork the repository and create a feature branch (`git checkout -b feat/my-change`).
2. Make your changes and add/update tests.
3. Verify all tests pass with `go test ./...`.
4. Open a pull request describing your changes.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
