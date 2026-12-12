# Contributing

1. Open an issue describing the behavior and OS/version. Do not share real secrets.
2. Fork/branch, keep changes focused and run `gofmt -w cmd internal`, `go test ./...` and `go vet ./...`.
3. Keep the runtime single-process and display-control API narrowly scoped.
4. Use mocked native sleep calls in automated tests; never trigger a monitor on a CI runner.
5. Verify native Apple imports on iPhone and Windows display power behavior on real hardware before claiming compatibility.
6. Do not commit personalized shortcuts, runtime state, passwords or pairing links. Only credential-free signed templates belong in `internal/screenoff/assets/templates`.

macOS/Windows platform implementations use OS-specific Go source files. The server, config, pairing logic and tests are shared.
