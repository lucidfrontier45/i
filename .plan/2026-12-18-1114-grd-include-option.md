# Support grd `--include` option

## Goal

Support `i add --include <KEYWORDS>` for grd, forwarding to `grd --include`, gated on grd >= 0.16.0.

## Background

grd v0.16.0 added `--include <KEYWORDS>`, which requires the asset name to contain every comma-separated keyword. `i` already persists grd flags such as `exclude` in `PackageEntry.Options` and forwards them via `grdDriver.appendCommonFlags` for both `install` and `upgrade`. `sync` and `upgrade` reuse persisted options through `specFromEntry`.

## Approach

1. `cmd/add.go`: add `Include string` to `AddOptions`, add a `--include` string flag ("Comma-separated asset-name substrings to require (grd)"), wire it through `RunE` and `buildAddOptions` as `options["include"]`.
2. `internal/manager/grd.go`: extend `appendCommonFlags` to emit `--include <val>` when non-empty.
3. Version gate in the driver: before building args in both `Install` and `Upgrade`, when `include` is set, query `grd --version` (via existing `cmdOutput`), parse the version token, and compare against `0.16.0` using `golang.org/x/mod/semver` (normalizing the missing `v` prefix). Error clearly if older, e.g. `grd >= 0.16.0 required for --include (found 0.15.2); run 'i get-grd --latest' to upgrade`. Gate lives in the driver so `add`, `sync`, and `upgrade` are all covered.
4. `README.md`: add `--include` row to the grd-specific options table.
5. Validation: `golangci-lint run --fix`, `go build ./...`, `go test ./...`. No new tests.

## Trade-offs

- Gating in the driver (execution time) instead of the `cmd` layer covers `sync`/`upgrade` for existing configs, not just `add`.
- Rejected duplicating version parsing in `cmd`; the driver is where `--include` is actually passed.
- No interaction with the existing per-key option merge logic needed.

## Open questions

None.

## Next step

Add the `--include` flag and option pass-through in `cmd/add.go`.
