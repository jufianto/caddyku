# Feature 4 — Richer `caddyku list`

**Status:** implemented
**Effort:** small
**Priority:** medium (after features 1–3)

## Problem

`caddyku list` currently regexes bare domain names out of the Caddyfile
(`internal.ListDomains`). It doesn't say which project a domain belongs to, where it routes,
or whether the route works — even though the managed-block labels already carry the project
name.

## Design

```
$ caddyku list
PROJECT     DOMAIN               UPSTREAM
myapp       myapp.com            myapp-backend:8080
myapp       api.myapp.com        myapp-backend:8080
another     another.localhost    another-web:3000
legacy      custom.example.com   (custom body)

$ caddyku list --check
PROJECT     DOMAIN               UPSTREAM               STATUS
myapp       myapp.com            myapp-backend:8080     OK
another     another.localhost    another-web:3000       container not running
```

- Default output: project (block label), domain, upstream — from the Caddyfile alone,
  no docker calls, so it stays instant.
- `--check`: adds the per-domain STATUS column by reusing feature 2's checks.

## Implementation

- Built entirely on `ParseManagedBlocks` from feature 2 (`internal/caddyfile.go`), replacing
  the `ListDomains` regex. Keep `ListDomains` only if something else still uses it — today
  `cmd/list.go` is its only caller, so it can be deleted.
- `--check` calls the same `internal/docker.go` helpers feature 2 introduces.
- Column alignment via `text/tabwriter` (stdlib).
- Unmanaged, hand-written blocks in the Caddyfile: list them with project `(unmanaged)` and
  no upstream, so the listing reflects the whole file.

## Acceptance criteria

- Plain `list` makes zero docker calls.
- `list --check` output matches `status` verdicts for the same setup.
- Entries defined with `body:` show `(custom body)` as upstream rather than being dropped.
