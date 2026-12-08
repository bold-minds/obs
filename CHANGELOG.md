# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] — 2026-12-08

### Security
- Dependencies bumped past the vulnerabilities govulncheck reported as
  reachable: OpenTelemetry v1.44.0 → v1.48.0 (GO-2026-6974,
  GO-2026-6505), golang.org/x/net v0.55.0 → v0.63.0 (GO-2026-6617,
  -6612, -6611, -6610, -6603, -5026), google.golang.org/grpc v1.81.1 →
  v1.85.0 (GO-2026-6348, -6061). govulncheck now reports none outside the
  standard library.

### Changed
- Minimum Go version is 1.26 (was 1.25): the fixed OpenTelemetry and
  x/net releases require it.
- `TrackScopeOperation` records the event category `scope_management`
  (it was an app-specific name).
- `TrackQueryExecution`'s second parameter is renamed `statement`; the
  type and behaviour are unchanged.
- Package and function docs describe what each call records and which
  sampling rate applies to it; leftover references to the private
  codebase obs was extracted from are gone, including
  `examples/migration`.
- `examples/basic` and `examples/generic` are now runnable `Example`
  functions in `example_test.go`, with checked output.
- README rewritten: accurate API list, configuration table checked
  against `config.go` (adds `OBS_VERSION`), how the two sampling layers
  combine, limitations, and examples that compile.
- CI is the shared bold-minds workflow: gofmt, go vet, go mod tidy,
  golangci-lint v2.15.0, tests on Linux/macOS/Windows with Go 1.26 and
  stable (race detector on Linux), a 95% coverage floor, govulncheck,
  CodeQL. The workflow token is read-only.
- Tests check the spans each function records, using the OpenTelemetry
  SDK's in-memory recorder. Coverage went from 59% to 97.8%.

### Fixed
- Spans now reach Honeycomb. The exporter was given
  `WithEndpoint("https://api.honeycomb.io")`, which expects a host
  without a scheme, so every export failed with an invalid-URL error.
  It now uses `WithEndpointURL("https://api.honeycomb.io/v1/traces")`.
- `TraceError` recognizes an error with `Code()` and `Message()` methods
  when it is wrapped (`fmt.Errorf("...: %w", err)`), not only when it is
  passed directly.
- `AddMemoryMetrics` caps heap and system memory at `math.MaxInt64`
  instead of converting `uint64` to `int64` unchecked.

### Removed
- `.github/badges/` and the CI steps that committed badge files. They
  had read "pending" since April, no README used them, and the commit
  step always skipped for lack of its key.

## [0.1.0] — 2026-12-08

First tagged release: OpenTelemetry tracing with a Honeycomb exporter
(its endpoint was wrong; fixed in 0.2.0), configuration from `OBS_*` environment variables, per-operation-type
sampling, tracked operations, and business events. Includes the
thread-safe sampling manager (`math/rand/v2`), non-recording spans for
skipped operations, and Dependabot updates through December 8th, 2026.

[Unreleased]: https://github.com/bold-minds/obs/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/bold-minds/obs/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/bold-minds/obs/releases/tag/v0.1.0
