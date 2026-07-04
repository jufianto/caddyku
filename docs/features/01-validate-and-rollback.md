# Feature 1 — Validate before reload, with rollback

**Status:** implemented
**Effort:** small
**Priority:** highest (safety)

## Problem

`add`, `remove`, and `sync` write the Caddyfile to disk and then reload Caddy. If a user's
custom `body:` contains a syntax error, the reload fails **after** the write, so the broken
Caddyfile stays on disk. From there:

- Every subsequent `add`/`sync` builds on the broken file.
- If the Caddy container restarts for any reason, it fails to start and **every site on the
  VPS goes down**, not just the one with the bad block.

## Design

Wrap every mutating operation in a write → validate → reload → rollback-on-failure sequence.

### New helper in `cmd/root.go` (or a new `cmd/apply.go`)

```go
// applyCaddyfile writes newContent, validates it inside the container,
// reloads Caddy, and restores oldContent if either step fails.
func applyCaddyfile(path, oldContent, newContent string, reload bool) error
```

Flow:

1. Write `newContent` to the Caddyfile.
2. Run `docker compose exec -T <caddy-service> caddy validate --config /etc/caddy/Caddyfile`
   (same exec pattern as `reloadCaddy()` in `cmd/root.go`).
3. If validation fails: restore `oldContent`, return an error that names the failing block
   (parse the domain/label out of caddy's stderr where possible).
4. If `reload` is true: run the existing reload. If reload fails, also restore and re-reload
   with the old content so the running config and the file stay in sync.

### Refactor in `internal/caddyfile.go`

`AddBlock`, `RemoveBlock`, and `SyncBlocks` currently read, mutate, and write in one call.
Split them so the command layer controls the write:

```go
// Pure: return the new content instead of writing it.
func AddBlockContent(content, label string, entries []DomainEntry) string
func RemoveBlockContent(content, label string) (string, error)
func SyncBlocksContent(content string, blocks map[string][]DomainEntry) string
```

Keep the existing exported functions as thin wrappers (read → *Content → write) so nothing
else breaks. The pure functions are also what makes feature 3 (`--dry-run`) nearly free.

### Callers to update

- `cmd/add.go` — both the `--config` and `--domain` paths
- `cmd/remove.go`
- `cmd/sync.go`

Each becomes: read old content → compute new content → `applyCaddyfile(...)`.

## Edge cases

- **Caddy container not running:** `caddy validate` can't exec. Fall back to writing without
  validation, but print a clear warning that the config was not validated.
- **`--no-reload` passed:** still validate (validation is exec, not reload). Only skip step 4.
- **Restore itself fails** (disk error): print both errors and the path so the user can
  recover manually; never fail silently.

## Acceptance criteria

- `caddyku add --config bad.yaml` (with an invalid `body:`) leaves the Caddyfile byte-identical
  to before the command ran, Caddy still serving, and prints which domain block failed validation.
- All existing happy paths behave exactly as today.
- Unit tests for the three pure `*Content` functions (they need no Docker).
