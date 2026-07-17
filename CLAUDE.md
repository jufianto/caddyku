# caddyku

Guidance for anyone (human or coding agent) working on caddyku. New contributors should
also read [CONTRIBUTING.md](CONTRIBUTING.md); the design rationale lives in
[docs/design-principles.md](docs/design-principles.md).

caddyku is a CLI wrapper around Caddy that manages a single shared reverse proxy for
multiple Docker Compose projects on one VPS. It edits one managed `Caddyfile` and reloads
Caddy — nothing more.

Docs split: `README.md` and `USAGE.md` at the root are **public-facing** (reference and
use-case guide). Everything under `docs/` is **internal** working material (design
principles, compatibility research, archived feature specs) — keep user docs out of there.

## Architecture

- One `caddy-proxy` compose project runs Caddy on ports 80/443. Apps join the shared
  `caddy-net` Docker network; Caddy routes to them by container name via Docker DNS.
- Each app project declares its domains in a `caddyku.yaml`; caddyku merges them into the
  shared `Caddyfile` as managed blocks delimited by `# BEGIN caddyku:<label>` /
  `# END caddyku:<label>`. The label is the project directory name (or sanitized domain for
  ad-hoc `add --domain`). caddyku only ever touches text inside these markers.
- Reload/exec goes through `docker compose exec` in the proxy dir (`reloadCaddy` in
  `cmd/root.go`); caddyku never talks to the Caddy admin API directly.

## Layout

- `main.go` — entrypoint, calls `cmd.Execute()`.
- `cmd/` — one file per Cobra command: `init` (bootstrap proxy), `init-app` (patch an app's
  compose + create caddyku.yaml), `add`, `remove`, `sync`, `reload`, `list`, `version`.
  Global flags (`--proxy-dir`, `--projects-dir`, `--caddy-service`) live in `root.go`.
- `internal/` — the actual logic:
  - `caddyfile.go` — managed-block read/write/replace/delete on the Caddyfile.
  - `config.go` — `caddyku.yaml` parsing (`AppConfig`, `DomainEntry`) and validation.
  - `compose.go` — patching an app's docker-compose.yml (join `caddy-net`, `container_name`).

## Conventions

- Go 1.26, dependencies are Cobra + yaml.v3 only — don't add more without a strong reason.
- A `DomainEntry` has either `upstream` (generates `reverse_proxy`) or a raw `body`, never
  both — enforced in `ValidateDomains`.
- Mutating commands support `--no-reload`; keep that pattern for new mutations.
- Errors go to the user via returned `error` from `RunE` (root prints them); progress
  messages via plain `fmt.Printf`.

## Build & release

```bash
go build ./...          # build
go vet ./...            # lint
go test ./...           # tests
```

Releases are built by GoReleaser (`.goreleaser.yaml`) via GitHub Actions on tag push;
`version`/`commit`/`date` in `cmd/root.go` are injected with ldflags — don't hardcode them.
