# caddyku Roadmap

caddyku's strength is that it stays small and honest: it edits one `Caddyfile` and reloads Caddy.
The next features should fix the tool's current sharp edges, not add surface area.

Guiding principles for anything we add:

- **Never break the shared Caddyfile.** One bad write takes down every site on the VPS.
- **Explain failures.** The most common problem is a silent 502; caddyku should be able to say why.
- **No new runtime dependencies.** Everything below is doable with the Go stdlib + `docker` CLI calls we already make.

## Planned features (in priority order)

| # | Feature | Spec | Effort | Value |
|---|---------|------|--------|-------|
| 1 | Validate before reload, with rollback | [features/01-validate-and-rollback.md](features/01-validate-and-rollback.md) | Small | Safety: a bad `body:` can currently leave the Caddyfile broken on disk |
| 2 | `caddyku status` | [features/02-status.md](features/02-status.md) | Medium | Diagnoses the "why is my domain 502ing" chain end to end |
| 3 | `--dry-run` for add/remove/sync | [features/03-dry-run.md](features/03-dry-run.md) | Small | Preview Caddyfile changes before touching a production VPS |
| 4 | Richer `caddyku list` | [features/04-richer-list.md](features/04-richer-list.md) | Small | Show project → domain → upstream instead of bare domain names |
| 5 | Declarative helpers in `caddyku.yaml` | [features/05-yaml-helpers.md](features/05-yaml-helpers.md) | Medium | Cover common Caddy patterns (www redirect, basic auth) without raw `body:` |

## Release plan

**Next release** ships features 1 + 2 together, with 3 falling out almost for free while building 1:

> "caddyku now can't break your Caddyfile, and can tell you why a domain is 502ing."

These two directly address the trust concerns anyone has before pointing a real VPS at a tool like this.

Features 4 and 5 follow in a later release; 4 reuses the Docker-inspection plumbing built for 2.

## Non-goals

- Becoming a Caddyfile DSL. Anything beyond the helpers in feature 5 stays in raw `body:`.
- Managing app containers (start/stop/deploy). caddyku only manages routing.
- Supporting non-Docker Caddy installs. The shared-proxy-on-`caddy-net` model is the product.
