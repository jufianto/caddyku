# Caddy compatibility — what caddyku can handle

caddyku's job is bookkeeping, not abstracting Caddy. The design rule: **anything Caddy can
do, you can run under caddyku** — simple things get YAML fields, everything else goes in
`body:` or hand-written config, and both paths are protected by in-container validation
with automatic rollback.

## Supported via YAML fields

| Caddy feature | How |
|---|---|
| Reverse proxy to a container | `upstream: name:port` |
| Load balancing over several upstreams | `upstream: "a:8080 b:8080"` (passed through verbatim) |
| www → apex redirect | `redirect_www: true` |
| Basic auth (protect staging) | `basic_auth: {user, hash}` |
| Multiple domains per app | multiple entries in `domains:` |
| Wildcard site addresses | `domain: "*.example.com"` (needs a DNS-challenge plugin, see below) |

## Supported via `body:` (raw Caddy directives inside the managed block)

Path routing (`handle`), header manipulation, websockets, gRPC/`h2c`, compression, custom
TLS options, rate limiting, `import` of your own snippets — anything that lives inside a
site block. caddyku indents it, validates it inside the container, and rolls back if it's
wrong. Upstreams referenced by `reverse_proxy` directives in the body are still
health-checked by `status`.

```yaml
domains:
  - domain: myapp.com
    body: |
      import mylog
      handle /uploads/* {
          reverse_proxy files:9000
      }
      handle {
          reverse_proxy frontend:80
      }
```

## Supported via hand-written Caddyfile content

caddyku only ever touches text between its `# BEGIN caddyku:` / `# END caddyku:` markers.
Everything else in the Caddyfile is preserved by `add`, `remove`, and `sync` — verified by
tests. That covers the whole-file constructs YAML can't express:

- **Global options block** — ACME email, `on_demand_tls`, server options. Write it at the
  top of `~/projects/caddy-proxy/Caddyfile`; managed blocks are always appended after it.
- **Snippets** — define `(mysnippet) { ... }` outside the markers, `import mysnippet`
  inside a `body:`.
- **Multi-address sites** (`a.com, b.com { ... }`) and any fully hand-managed site.
  `caddyku list` shows them as `(unmanaged)`.

## Supported via a custom Caddy image

Anything needing a Caddy plugin — DNS providers for wildcard certs, rate-limit modules,
etc. Edit `~/projects/caddy-proxy/docker-compose.yml` and swap `image: caddy:latest` for
your own build (e.g. via `xcaddy`). caddyku never touches the image, and because
validation runs **inside your container**, plugin directives validate correctly.

## Problems caddyku catches for you

| Problem | What happens |
|---|---|
| Syntax error in a `body:` | Validation fails, previous Caddyfile restored, error names the block |
| Reload failure | Previous Caddyfile restored; Caddy keeps serving the old config |
| Two projects claim the same domain | `sync`/`add`/`init-app` refuse before writing, naming both projects |
| Same domain twice in one caddyku.yaml | Rejected at parse time |
| Upstream container stopped / renamed / not on caddy-net | `caddyku status` says exactly which |
| External upstream (`host.docker.internal`, IPs, DNS names) | `status` marks it `skipped (external upstream)` — no false alarm |
| Proxy container not running during a change | Caddyfile written with a warning, validation/reload skipped |
| `caddy fmt` warnings on reload | Generated output is fmt-clean (tabs) |

## Known limitations (accepted trade-offs)

- **`sync` scans one directory level** (`~/projects/*/caddyku.yaml`). Nested projects
  need `--projects-dir` pointed at their parent.
- **`status` checks container names**, not compose network aliases. Use `container_name`
  (which `init-app` sets up) and `status` is accurate.
- **Hand edits inside managed markers are overwritten** by the next `add`/`sync`. Edit
  the project's `caddyku.yaml` instead, or move the block outside the markers to own it.
- **A stopped container whose name contains a dot** is classified as an external upstream
  and skipped by `status`. Avoid dots in container names.
- The label parser assumes managed blocks keep the shape caddyku generates. Don't
  hand-reformat inside the markers (you have no reason to — caddyku regenerates them).

If you hit a Caddy feature that doesn't fit any of these paths, that's a bug in this
document — file it.
