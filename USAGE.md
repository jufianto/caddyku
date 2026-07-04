# caddyku — Usage Guide

Everything you need in one document: what caddyku is, why it exists, and how to use every
feature. (For flag-by-flag reference, see the [README](README.md).)

## What problem does this solve?

You have one VPS and several Docker Compose projects on it — a personal app, an API, a
staging site. Each of them needs a domain with HTTPS. The clean way to do that is **one
shared reverse proxy**: a single Caddy container listens on ports 80/443 for the whole
machine and forwards each domain to the right app container.

Caddy itself already does the hard parts (HTTPS certificates, renewals, zero-downtime
reloads). The annoying part is the bookkeeping: every time you add, move, or remove an app
you have to hand-edit the shared `Caddyfile`, keep container names and networks in sync,
and reload Caddy without breaking the other sites.

**caddyku is that bookkeeper.** Each app declares its domains in a small `caddyku.yaml`
in its own folder, and caddyku merges them into the shared Caddyfile and reloads Caddy.
That's the whole tool.

```
~/projects/
├── caddy-proxy/          ← ONE Caddy for the whole VPS (ports 80/443)
│   ├── docker-compose.yml
│   └── Caddyfile         ← caddyku manages this file
│
├── myapp/
│   ├── docker-compose.yml
│   └── caddyku.yaml      ← "myapp.com goes to myapp-backend:8080"
│
└── another-app/
    ├── docker-compose.yml
    └── caddyku.yaml      ← "other.com goes to other-web:3000"
```

How the traffic flows: every app container joins a shared Docker network called
`caddy-net`. On that network, Docker's built-in DNS lets Caddy reach each app by its
**container name**. So `reverse_proxy myapp-backend:8080` means "forward to the container
named `myapp-backend` on port 8080". Your apps never expose ports to the internet — only
Caddy does.

## Setting up (once per VPS)

```bash
caddyku init                 # creates ~/projects/caddy-proxy/ with compose file + empty Caddyfile
cd ~/projects/caddy-proxy
docker compose up -d         # start the shared Caddy
```

Done. Caddy is now running and waiting for domains.

## The everyday workflow

### Use case 1: "I have an app, put it online"

Your app lives in `~/projects/myapp` with a `docker-compose.yml`. One command wires
everything up:

```bash
caddyku init-app \
  --dir ~/projects/myapp \
  --service backend \
  --container myapp-backend \
  --domain myapp.com \
  --upstream myapp-backend:8080
```

This does three things:

1. Patches your compose file so the `backend` service joins `caddy-net` and has a
   predictable `container_name`.
2. Writes `~/projects/myapp/caddyku.yaml` recording the domain.
3. Adds `myapp.com` to the shared Caddyfile and reloads Caddy.

Then restart the app so it actually joins the network:

```bash
cd ~/projects/myapp && docker compose up -d
```

Visit `https://myapp.com` — the certificate is automatic.

### Use case 2: "Quickly point a domain at something"

No project file needed, just a one-off route:

```bash
caddyku add --domain api.myapp.com --upstream myapp-backend:8080
```

And to take it away again:

```bash
caddyku remove --domain api.myapp.com
```

### Use case 3: "Rebuild everything from the project files"

`sync` is the command you'll use most once you have a few apps. It scans every
`~/projects/*/caddyku.yaml`, rebuilds the whole Caddyfile from them, and reloads:

```bash
caddyku sync
```

It's safe to run any time — it only touches the blocks it manages, deletes blocks for
projects you removed, and leaves anything you wrote in the Caddyfile by hand alone. Think
of it as "make the Caddyfile match my project folders again."

### Use case 4: "I'm scared to touch production — show me first"

Every mutating command takes `--dry-run`, which prints the change as a diff and writes
**nothing**:

```bash
caddyku sync --dry-run
```

```
--- Caddyfile (current)
+++ Caddyfile (proposed)
 myapp.com {
-    reverse_proxy myapp-backend:8000
+    reverse_proxy myapp-backend:8080
 }
```

Happy with it? Run the same command without `--dry-run`.

### Use case 5: "My domain shows a 502 — why?"

This is the most common problem with the shared-proxy setup, and it's always one of the
same causes: the app container isn't running, it never joined `caddy-net`, or its name
doesn't match the upstream. `status` checks the entire chain and tells you which one:

```bash
caddyku status
```

```
caddy-proxy: running (caddy-proxy)
caddy-net:   exists (3 container(s) attached)

DOMAIN              UPSTREAM             STATUS
myapp.com           myapp-backend:8080   OK
staging.other.com   other-backend:3000   container not running
old.example.com     legacy-api:9000      container not on caddy-net
```

The fixes map one-to-one:

- **container not running** → `cd` into that project and `docker compose up -d`
- **container not on caddy-net** → run `caddyku init-app` for it (or add the network to
  its compose file), then `docker compose up -d`
- **caddy-proxy: NOT RUNNING** → `cd ~/projects/caddy-proxy && docker compose up -d`

`status` exits non-zero when something is wrong, so you can use it in cron jobs or CI.

### Use case 6: "What's on this server?"

```bash
caddyku list
```

```
PROJECT       DOMAIN            UPSTREAM
myapp         myapp.com         myapp-backend:8080
myapp         api.myapp.com     myapp-backend:8080
another-app   other.com         other-web:3000
(unmanaged)   hand-written.com
```

Add `--check` to include the same health column as `status`.

## The safety net (you get this for free)

Before caddyku's changes, a typo in your config could be written to the Caddyfile, fail
on reload, and stay there broken — and if Caddy ever restarted, **every site on the VPS
went down**.

Now every `add`, `remove`, and `sync`:

1. writes the new Caddyfile,
2. runs `caddy validate` inside the container,
3. reloads only if validation passed,
4. and if **anything** fails, puts the previous Caddyfile back and tells you which
   domain block was broken.

You don't have to do anything to get this — it's how the commands work. The worst case is
an error message, never a broken server.

## caddyku.yaml — the per-app config file

This is the only file you write yourself. Minimal version:

```yaml
service: backend              # which service in docker-compose.yml joins caddy-net
container: myapp-backend      # its container name (Caddy routes to this)
domains:
  - domain: myapp.com
    upstream: myapp-backend:8080
  - domain: api.myapp.com
    upstream: myapp-backend:8080
```

### Password-protect a site (e.g. staging) and redirect www

The two most common extras have their own fields — no Caddy knowledge needed:

```yaml
domains:
  - domain: myapp.com
    upstream: myapp-backend:8080
    redirect_www: true        # www.myapp.com → myapp.com (308)
    basic_auth:               # browser password prompt
      user: admin
      hash: "$2a$14$..."      # bcrypt — generate with the command below
```

```bash
cd ~/projects/caddy-proxy
docker compose exec caddy caddy hash-password    # type the password, paste the hash
```

### Full control when you need it

For anything more exotic, replace `upstream` with `body:` and write raw Caddy directives.
caddyku still manages the block, and validation still protects you from typos:

```yaml
domains:
  - domain: myapp.com
    body: |
      handle /uploads/* {
          reverse_proxy myapp-files:9000
      }
      handle {
          reverse_proxy myapp-frontend:80
      }
```

Rules: a domain uses `upstream` **or** `body`, never both. `redirect_www`/`basic_auth`
combine with `upstream` only — with `body` you write everything yourself.

## Command cheat sheet

| Command | When you reach for it |
|---|---|
| `caddyku init` | Once, when setting up a new VPS |
| `caddyku init-app` | Once per app, to wire it into the proxy |
| `caddyku add` | Point a domain at a container right now |
| `caddyku remove` | Take a domain down |
| `caddyku sync` | Make the Caddyfile match all your `caddyku.yaml` files |
| `caddyku status` | Something is 502ing — find out why |
| `caddyku list` | See every domain on the server |
| `caddyku reload` | Manually reload Caddy (rarely needed — the others do it for you) |
| `caddyku upgrade` | Update caddyku itself to the latest release (`--check` to just look) |

Flags that work on `add` / `remove` / `sync`:

- `--dry-run` — preview the Caddyfile diff, change nothing
- `--no-reload` — write and validate, but don't reload Caddy yet

Global flags (defaults fit the standard layout): `--proxy-dir` (`~/projects/caddy-proxy`),
`--projects-dir` (`~/projects`), `--caddy-service` (`caddy`).

## Can it handle my complicated Caddy setup?

Almost certainly. Anything Caddy can do runs under caddyku through one of four paths, and
validation-with-rollback protects all of them:

1. **YAML fields** — proxying, load balancing (`upstream: "a:8080 b:8080"`), www
   redirect, basic auth, wildcard domains.
2. **`body:`** — anything that lives inside a site block: path routing, headers,
   websockets, gRPC, custom TLS, `import` of your snippets.
3. **Hand-written Caddyfile content** — whole-file constructs like the global options
   block (ACME email, `on_demand_tls`) and snippet definitions. Write them at the top of
   the Caddyfile; caddyku never touches anything outside its `# BEGIN/END caddyku:`
   markers, and `list` shows your hand-written sites as `(unmanaged)`.
4. **A custom Caddy image** — for plugins (DNS-challenge wildcard certs, rate limiting):
   swap `image:` in the proxy's compose file. Validation runs inside *your* container, so
   plugin directives validate correctly.

Two things to know: use `container_name` for upstreams (network aliases aren't
health-checked — `init-app` sets this up for you), and edit `caddyku.yaml` rather than
hand-editing inside the markers, because caddyku regenerates those blocks.

## Mental model in one paragraph

One Caddy container owns ports 80/443 for the whole machine. Every app declares "my
domain → my container:port" in its own `caddyku.yaml`. `caddyku sync` compiles those
declarations into the shared Caddyfile and reloads Caddy — validating first, rolling back
on failure. `caddyku status` tells you why something isn't reachable. Everything else is
plumbing around those two ideas.
