# Siroq Studio

Visual mediation studio for **[Siroq ESB](https://github.com/tranchida/siroq)** and **[GoCamel](https://github.com/tranchida/gocamel)** YAML DSL bundles.

Siroq Studio runs as a single self-contained Go binary (with an embedded React + React Flow web UI) that edits native Siroq mediation directories directly on disk (`mediation.yaml`, `routes/*.yaml`, `scripts/*.js`, `tests/*.test.yaml`), storing canvas coordinates in `.siroqstudio/layout.json` (automatically ignored by the Siroq bundle packer).

## Features

- **Visual Route Editor**: Drag-and-drop or click-to-add palette for Siroq / GoCamel connectors (`nats-js`, `nats`, `direct`, `seda`, `timer`, `cron`, `http`, `file`, `sql`, `kafka`, `redis`, `sftp`, `smb`, `mail`, `mongodb`, `grpc`, `openai`, `anthropic`, `ollama`...) and EIPs (`script`, `choice`, `aggregate`, `split`, `setBody`, `setHeader`, `setProperty`, `filter`, `validate`, `enrich`, `pollEnrich`, `wireTap`, `toD`, `marshal`/`unmarshal`, `delay`, `throttle`, `stop`, plus verbatim `rawStep` YAML fallback).
- **Lossless Round-Trip**: Reads and writes native `siroq/v1` manifests and multi-file `routes/*.yaml` GoCamel YAML DSL without losing unsupported steps.
- **Siroq-Aware Validation**: Validates naming constraints (`^[a-z0-9][a-z0-9_-]{0,62}$`), GoCamel Simple expressions, `nats-js` DLQ/maxDeliver rules, undeclared `{{prop:...}}` / `{{secret:...}}` placeholders, and `Authorization` audit masking.
- **Built-in Scripts & Offline Tests**: Edit `scripts/*.js` (goja processors) and `tests/*.test.yaml` directly in the drawer, scaffold missing files safely, and run `siroq test` offline from the UI.

## Quick Start

### Build

```bash
make build
```

This builds the frontend (`web/dist`), embeds it into `internal/server/dist`, and compiles `bin/siroqstudio`.

### Run the Studio UI

```bash
./bin/siroqstudio serve --dir /path/to/my-mediation --open
```

By default, Siroq Studio listens on `http://127.0.0.1:8090` (`--addr` to override).

### CLI Subcommands

```bash
# Start web UI (default subcommand)
siroqstudio serve --addr 127.0.0.1:8090 --dir . --open

# Validate mediation.yaml and routes
siroqstudio validate --dir .

# Scaffold missing bundle files (mediation.yaml, routes, scripts/siroq.d.ts, stubs, tests)
siroqstudio export --dir .

# Run offline integration tests via the siroq CLI
siroqstudio test --dir .
```

### Tests

```bash
make test
```

## License

Apache License 2.0 — see [LICENSE](LICENSE).
