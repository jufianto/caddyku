# Design principles & non-goals

caddyku's strength is that it stays small and honest: it edits one `Caddyfile` and reloads
Caddy. These principles keep it that way — read them before adding anything.

## Principles

- **Never break the shared Caddyfile.** One bad write takes down every site on the VPS.
  Validate in-container before reload, and roll back on failure.
- **Explain failures.** The most common problem is a silent 502; caddyku should be able to
  say why (that's what `caddyku status` is for).
- **No new runtime dependencies.** Everything should be doable with the Go stdlib +
  the `docker` CLI calls we already make. Build-time deps stay at Cobra + `yaml.v3`.

## Non-goals

- **Becoming a Caddyfile DSL.** Simple things get YAML fields (`redirect_www`,
  `basic_auth`); anything beyond that stays in raw `body:`.
- **Managing app containers** (start/stop/deploy). caddyku only manages routing.
- **Supporting non-Docker Caddy installs.** The shared-proxy-on-`caddy-net` model is the
  product.

---

*The initial v0.x feature set (validate/rollback, `status`, `--dry-run`, richer `list`,
YAML helpers, `upgrade`) has all shipped. The original specs are archived under
[archive/](archive/).*
