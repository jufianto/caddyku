# Feature 5 — Declarative helpers in `caddyku.yaml`

**Status:** implemented
**Effort:** medium
**Priority:** later (after 1–4)

## Problem

Anything beyond a plain `reverse_proxy` forces users into raw Caddyfile syntax via `body:`.
The two requests that come up constantly — a www redirect and password-protecting a staging
site — shouldn't require knowing Caddy directives.

## Design

Two new optional fields per domain entry, composable with `upstream` (but not with `body:` —
if you're writing raw Caddy config, you own the whole block):

```yaml
domains:
  - domain: myapp.com
    upstream: myapp-backend:8080
    redirect_www: true          # also serve www.myapp.com as a 308 to myapp.com
    basic_auth:                 # protect the site
      user: admin
      hash: "$2a$14$..."        # bcrypt, from `caddy hash-password`
```

Generated Caddyfile for the example:

```
www.myapp.com {
    redir https://myapp.com{uri} 308
}

myapp.com {
    basic_auth {
        admin $2a$14$...
    }
    reverse_proxy myapp-backend:8080
}
```

## Implementation

- Extend `DomainEntry` in `internal/config.go`:

  ```go
  type BasicAuth struct {
      User string `yaml:"user"`
      Hash string `yaml:"hash"`
  }
  type DomainEntry struct {
      Domain      string     `yaml:"domain"`
      Upstream    string     `yaml:"upstream"`
      Body        string     `yaml:"body"`
      RedirectWWW bool       `yaml:"redirect_www"`
      BasicAuth   *BasicAuth `yaml:"basic_auth"`
  }
  ```

- Validation additions in `ValidateDomains`:
  - `redirect_www` / `basic_auth` are rejected when combined with `body:`.
  - `basic_auth` requires both `user` and a hash that looks like bcrypt (`$2...`); point the
    error message at `docker compose exec caddy caddy hash-password`.
  - `redirect_www` is rejected on domains that already start with `www.` or are wildcards.

- Generation lives in `caddyfileBlock` in `internal/caddyfile.go`, which currently only emits
  `reverse_proxy` or the indented body. The www redirect is emitted as an extra site block
  inside the same managed block, so add/remove/sync semantics don't change.

- Docs: extend the `caddyku.yaml` format section in README.md.

## Non-goals

Deliberately not adding more knobs (headers, rate limits, compression, matchers…). The rule:
a helper earns a YAML field only when it's (a) requested constantly and (b) has one obvious
right output. Everything else stays `body:` — that escape hatch is why caddyku can stay small.

## Acceptance criteria

- The example above round-trips through `add --config` and `sync` to exactly the shown output.
- Invalid combinations fail at config-parse time with actionable messages, before any write.
- Unit tests for generation and validation; no Docker needed.
