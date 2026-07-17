# Contributing to caddyku

Thanks for your interest in improving caddyku! This is a small, focused tool, so
contributions that keep it simple are especially welcome.

## What caddyku is (and isn't)

caddyku is a thin CLI wrapper that manages a single shared Caddy reverse proxy for
multiple Docker Compose projects. It edits one managed `Caddyfile` and reloads Caddy —
nothing more. Please keep changes aligned with that scope; features that turn it into a
full orchestration tool are likely out of scope.

## Getting started

You'll need Go 1.26 or newer.

```bash
git clone https://github.com/jufianto/caddyku.git
cd caddyku
go build ./...
```

## Before you open a pull request

Run the full check suite and make sure it's green:

```bash
go build ./...   # builds
go vet ./...     # lints
go test ./...    # tests
```

Please also:

- Keep dependencies to Cobra + `yaml.v3` unless there's a strong reason to add more.
- Follow the existing code layout — one file per command in `cmd/`, core logic in
  `internal/`.
- Add or update tests for behavior changes.
- Update `README.md` / `USAGE.md` if you change user-facing behavior. (`docs/` is internal
  working material — user docs stay at the repo root.)
- Add an entry to `CHANGELOG.md` under an "Unreleased" section.

## Reporting bugs & requesting features

Open an issue on GitHub. For bugs, please include:

- What you ran and what you expected
- What actually happened (error output, relevant `Caddyfile` snippet)
- Your caddyku version (`caddyku version`) and OS

## Commit messages

We loosely follow [Conventional Commits](https://www.conventionalcommits.org/)
(`feat:`, `fix:`, `docs:`, `chore:` …) — it keeps the changelog and release notes tidy.

## License

By contributing, you agree that your contributions will be licensed under the
[MIT License](LICENSE).
