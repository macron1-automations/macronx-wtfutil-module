# macronx-wtfutil-module

A `wtfutil` module that displays Macronx inbox item counts (**Unprocessed**, **Processed**, and **Archived**) from `GET /api/v1/inboxes`.

## Environment Variables

- `MACRONX_API_URL` — Base URL of your Macronx instance (e.g. `https://macronx.example.com`)
- `MACRONX_API_TOKEN` — Bearer token for API authentication

## Integration with `wtfutil`

1. Copy `modules/macronx/` into your `wtfutil` repository under `modules/macronx/`.
2. Register the `macronx` module in `wtfutil`'s module registry (`app/widget_maker.go`).
3. Add the module to your `~/.config/wtf/config.yml`:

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
```

Press `r` while the widget is focused to refresh manually.
