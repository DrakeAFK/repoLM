# Changelog

## Unreleased

- Added automation-first `generate`, `inspect`, `select`, and `init` commands.
- Added `.repolm.yaml` config support with CLI-over-config precedence.
- Added deterministic scanning, omission reasons, token budgeting, and Git-backed candidate discovery.
- Added default secret blocking with explicit allow-list overrides.
- Added schema v2 manifests and full/delta rendering behavior.
- Added focused tests and CI coverage for formatting, vet, unit tests, and race tests.

## Release Checklist

- Run `gofmt -w .`.
- Run `go vet ./...`.
- Run `go test ./...`.
- Run `go test -race ./...`.
- Confirm README command examples match `repolm --help`.
- Tag with semantic versioning and publish using `go install github.com/drakeafk/repolm/cmd/repolm@<tag>`.
