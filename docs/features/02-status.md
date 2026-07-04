# Feature 2 — `caddyku status`

**Status:** implemented
**Effort:** medium
**Priority:** high (highest user-facing value)

## Problem

The most common failure with the shared-proxy architecture is a silent 502. The causes are
always one of a short list, but today the user has to know Docker well enough to check each
one by hand:

- the app container never joined `caddy-net`
- the container name doesn't match the `upstream` in the Caddyfile
- the app container isn't running at all
- the caddy-proxy itself isn't running

## Design

One command that checks the whole routing chain and prints a verdict per domain.

```
$ caddyku status
caddy-proxy: running (caddy-proxy-caddy-1)
caddy-net:   exists (3 containers attached)

DOMAIN               UPSTREAM               STATUS
myapp.com            myapp-backend:8080     OK
api.myapp.com        myapp-backend:8080     OK
staging.other.com    other-backend:3000     container not running
old.example.com      legacy-api:9000        container not on caddy-net
custom.example.com   (custom body)          skipped
```

Exit code 0 if everything is OK, 1 if any check fails — so it can be used in scripts/CI.

### Checks, in order

1. **Proxy running:** `docker compose ps --format json <caddy-service>` in `--proxy-dir`
   (same `cmd.Dir = proxyDir` pattern as `reloadCaddy()`).
2. **Network exists:** `docker network inspect caddy-net` — also yields the list of attached
   container names in one call.
3. **Per domain:** parse managed blocks from the Caddyfile, extract each entry's upstream
   container name (the part before `:`), then check against `docker ps` output and the
   network-attachment list from step 2.

Three `docker` invocations total, regardless of domain count.

### Implementation notes

- New file `cmd/status.go`; Docker inspection helpers in a new `internal/docker.go`
  (`ComposePS`, `NetworkContainers`, `RunningContainers`) so feature 4 can reuse them.
- Parsing domains + upstreams out of managed blocks needs a real block parser in
  `internal/caddyfile.go`:

  ```go
  type ManagedBlock struct {
      Label   string
      Entries []DomainEntry
  }
  func ParseManagedBlocks(content string) []ManagedBlock
  ```

  This replaces the regex-only `ListDomains` approach and is shared with feature 4.
- Entries defined via `body:` have no single upstream to check — report them as `skipped`
  (optionally scan the body for `reverse_proxy <host>:<port>` lines as a best effort later).

## Edge cases

- Caddyfile has unmanaged (hand-written) blocks: ignore them; status only covers managed blocks.
- `docker` binary missing or daemon down: fail fast with one clear error, not per-row noise.
- Network name is currently hard-coded as `caddy-net` in init templates; keep the constant in
  one place (`internal/docker.go`) so a future `--network` flag has a single home.

## Acceptance criteria

- Each of the four failure causes above produces a distinct, accurate STATUS message.
- Healthy setup prints all OK and exits 0; any failure exits 1.
- Runs in O(1) docker calls, not O(domains).
