# Contributing to DozeDesk

Current baseline v0.4.3. The current feature boundary includes 16-language browser/CLI UI, private mpv IPC, viewing presets and shared-display session safety; maintenance, correctness, security and documentation are welcome. New feature proposals belong in the [roadmap](docs/ROADMAP.md), not silently enabled controls.

## Before changing code

Read the [architecture](docs/engineering/dozedesk-architecture.md), [API contract](docs/API.md), [security model](docs/SECURITY.md) and [test boundaries](docs/engineering/TESTING.md). Keep the single Go agent, exact private endpoints, legacy API compatibility and zero idle macOS workers for read-only/hardware-only sessions without a timer. Prefer a small change with measured benefit; no arbitrary commands, cloud dependency or extra resident helper.

## Build and validate

Use Go 1.26.12 for production builds (go.mod toolchain); Go 1.23 is checked for source compatibility only.

```bash
gofmt -w cmd internal
go mod verify
go test ./...
go test -race ./...
go vet ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
python3 scripts/check-docs.py
python3 scripts/i18n/generate.py --check
```

For native integration and release checks see [testing](docs/engineering/TESTING.md). Use disposable jobs and mocked display effects; never turn off a CI desktop or operate a real user timer. Do not equate cross-compilation with physical hardware validation. Report skipped tests explicitly.

## Localization

See [locale guide](docs/LOCALIZATION.md). Update both applicable translation tables, regenerate catalogs, validate every locale and check narrow/RTL layouts. Preserve protocol identifiers and avoid network translation dependencies.

## Documentation and evidence

Update the user guide, architecture, API and validation matrix affected by a change, including the Chinese overview. Label measured results with version, platform, method and limits; never rewrite history to claim tests were performed on a newer build. Keep canonical current docs separate from historical ADRs and raw evidence. Do not commit credentials, private URLs, logs or personalized shortcuts. Only credential-free signed templates belong in the embedded assets directory.

Open a focused issue or pull request with reproducible steps, actual evidence, risk/rollback and documentation impact. See [security policy](SECURITY.md) for private vulnerability reporting.
