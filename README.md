# macronx-wtfutil-module

A `wtfutil` module that displays Macronx inbox item counts (**Unprocessed**, **Processed**, and **Archived**) from `GET /api/v1/inboxes`.

## How It Works

The module consists of three components under `modules/macronx/`:

- **API Client (`client.go`)**: Sends `GET <apiURL>/api/v1/inboxes` with `Authorization: Bearer <apiToken>` and `Accept: application/json` (10-second HTTP timeout). It decodes the JSON array of inbox items and tallies each item into one of three buckets:
  - **Archived** (`archived: true`)
  - **Processed** (`processed: true` and not archived)
  - **Unprocessed** (all other items)
- **Settings (`settings.go`)**: Loads `apiURL` and `apiToken` from `~/.config/wtf/config.yml`, falling back to the `MACRONX_API_URL` and `MACRONX_API_TOKEN` environment variables if not set in YAML.
- **Widget (`widget.go`)**: Renders a `wtfutil` `TextWidget` (default title `Macronx`) displaying color-coded counts (`Unprocessed`, `Processed`, `Archived`), or an error message if the API request fails. Pressing `r` while the widget is focused triggers a manual refresh.

## Installation

### Prerequisites

- Go toolchain installed
- A local clone of [`wtfutil`](https://github.com/wtfutil/wtf)

### Option A: Automated Install Script

This repository includes `scripts/install-into-wtfutil.sh` to sync the module into your local `wtfutil` checkout, run tests, and install the `wtf` binary:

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
