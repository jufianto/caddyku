# Feature 6 — `caddyku upgrade`

**Status:** implemented
**Effort:** small

## Problem

Installing caddyku means downloading a release tarball by hand or `go install`. Once it's
on a VPS there is no easy way to update it — users must repeat the manual install.

## Design

Self-update from GitHub Releases, the same pattern as `caddy upgrade`:

```
$ caddyku upgrade --check
Current version: 0.2.0
Latest release:  0.3.0
Run 'caddyku upgrade' to install it.

$ caddyku upgrade
...
Upgraded /usr/local/bin/caddyku to v0.3.0
```

Flow:

1. `GET api.github.com/repos/jufianto/caddyku/releases/latest` → tag + asset URLs.
2. Equal to the ldflags-injected `version` → "Already up to date."
3. Download `caddyku_{GOOS}_{GOARCH}.tar.gz` (`.zip` on Windows) and `checksums.txt`;
   verify the archive's SHA-256 before touching anything.
4. Extract the `caddyku` binary and atomically replace `os.Executable()` (symlinks
   resolved): write a temp file in the same directory, chmod 0755, rename over. On
   Windows the running exe is renamed to `.old` first.

Everything uses the stdlib (`net/http`, `archive/tar`, `archive/zip`, `crypto/sha256`) —
no new dependencies. Pure parts (asset naming, checksum parsing/verify, extraction,
replacement) live in `internal/upgrade.go` with unit tests; `cmd/upgrade.go` is the thin
network + orchestration layer.

## Edge cases

- **Binary in a root-owned dir** (`/usr/local/bin`): temp-file creation or rename fails →
  error suggests re-running with sudo.
- **Source build** (`version == "dev"`): proceeds with a note that the dev binary will be
  replaced by the latest release.
- **No asset for the platform / missing checksum entry**: explicit errors, nothing
  replaced.
- GitHub API unauthenticated rate limit (60/h) is far above any real usage.

## Acceptance criteria

- A binary stamped with an old version replaces itself with the latest real release and
  `caddyku version` reports the new version afterwards (verified against v0.2.0).
- `--check` never modifies anything.
- Checksum mismatch aborts before the executable is touched.
