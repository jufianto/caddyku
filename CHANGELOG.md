# Changelog

All notable changes to caddyku are documented here. Versions follow
[SemVer](https://semver.org); the format follows [Keep a Changelog](https://keepachangelog.com).

## [v0.3.0] — 2026-07-05

### Added

- **`caddyku upgrade`** — self-update from GitHub Releases: downloads the binary for the
  current platform, verifies its SHA-256 against the release checksums, and atomically
  replaces itself. `--check` only reports whether a newer release exists.

## [v0.2.0] — 2026-07-05

The safety-and-diagnostics release: caddyku can no longer break your Caddyfile, and can
tell you why a domain is 502ing.

### Added

- **Validation with rollback** — every mutating command (`add`, `remove`, `sync`,
  `init-app`) now runs `caddy validate` inside the container before reloading. If
  validation or the reload fails, the previous Caddyfile is restored and the error names
  the offending block. A broken config can never be left on disk.
- **`caddyku status`** — checks the whole routing chain: proxy running, `caddy-net`
  exists, and every domain's upstream container running and attached to the network.
  Exits non-zero on problems, so it works in scripts and health checks.
- **`--dry-run`** on `add`, `remove`, and `sync` — prints the pending Caddyfile change as
  a diff without writing anything or touching docker.
- **Richer `caddyku list`** — shows project → domain → upstream (including hand-written
  `(unmanaged)` blocks); `--check` adds the same health verdicts as `status`.
- **`redirect_www` and `basic_auth`** fields in `caddyku.yaml` — www 308 redirect and
  bcrypt basic auth without writing raw Caddy config. Validated at parse time.
- **Duplicate-domain detection** — `sync` fails naming both projects when two
  `caddyku.yaml` files claim the same domain; `add`/`init-app` refuse a domain already
  managed under another project.
- **`USAGE.md`** — a complete guide organized by use case.

### Fixed

- `remove --domain` now finds the domain in whichever managed block declares it (it
  previously could not remove domains added via a project's `caddyku.yaml`), removes a
  generated www redirect along with its domain, and drops the block when empty.
- `status`/`list --check` no longer false-alarm on external upstreams
  (`host.docker.internal`, IPs, dotted DNS names) and now check every host of
  multi-upstream and `body:`-based `reverse_proxy` directives.
- Generated Caddyfile output is tab-indented and byte-identical to `caddy fmt`, removing
  the "Caddyfile input is not formatted" warning on every reload.
- `caddy reload` is executed without TTY allocation (`-T`), fixing reloads from
  non-interactive shells (cron, CI, SSH scripts).
- `sync` quietly skips a `caddyku.yaml` that has no domains (compose-only configs)
  instead of warning.
- `list` recognizes multi-address site blocks (`a.com, b.com { ... }`) and no longer
  mistakes snippet definitions or the global options block for sites.
- Runtime errors no longer print command usage and the error message twice.

### Changed

- Toolchain updated to Go 1.26.

## [v0.1.2] — earlier

- Reworked `init-app` configuration flow (`--compose-file`, config-first setup).

## [v0.1.1] — earlier

- Support custom Caddy configuration per domain via `body:` in `caddyku.yaml`.

## [v0.1.0] — earlier

- Initial release: `init`, `init-app`, `add`, `remove`, `sync`, `reload`, `list`.

[v0.3.0]: https://github.com/jufianto/caddyku/compare/v0.2.0...v0.3.0
[v0.2.0]: https://github.com/jufianto/caddyku/compare/v0.1.2...v0.2.0
[v0.1.2]: https://github.com/jufianto/caddyku/compare/v0.1.1...v0.1.2
[v0.1.1]: https://github.com/jufianto/caddyku/compare/v0.1.0...v0.1.1
[v0.1.0]: https://github.com/jufianto/caddyku/releases/tag/v0.1.0
