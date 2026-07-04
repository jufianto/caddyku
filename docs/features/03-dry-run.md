# Feature 3 — `--dry-run` for add / remove / sync

**Status:** implemented
**Effort:** small (mostly falls out of feature 1's refactor)
**Priority:** medium

## Problem

`sync` rewrites every managed block in the shared Caddyfile. On a production VPS that's a
leap of faith: there is no way to see what would change before it happens.

## Design

Add a `--dry-run` flag to `add`, `remove`, and `sync`:

```
$ caddyku sync --dry-run
Scanning /home/jufi/projects for caddyku.yaml files...
  found: /home/jufi/projects/myapp/caddyku.yaml (2 domain(s))

--- Caddyfile (current)
+++ Caddyfile (after sync)
@@
 # BEGIN caddyku:myapp
 myapp.com {
-    reverse_proxy myapp-backend:8000
+    reverse_proxy myapp-backend:8080
 }
+api.myapp.com {
+    reverse_proxy myapp-backend:8080
+}
 # END caddyku:myapp

No changes written. Run without --dry-run to apply.
```

With no differences: print `No changes.` and exit 0.

## Implementation

Feature 1 splits the mutations into pure functions (`AddBlockContent`, `RemoveBlockContent`,
`SyncBlocksContent`) that return the new content without writing. Dry-run is then:

1. Read current content (`internal.ReadCaddyfile`).
2. Compute new content with the pure function.
3. Diff and print instead of calling `applyCaddyfile`.

For the diff, write a small line-based unified diff in `internal/diff.go` — the inputs are
one config file, so a simple LCS-free implementation (or even plain old/new block printing
per label) is fine. **No new dependencies.**

`--dry-run` implies `--no-reload` and skips validation (nothing is written to validate).

## Acceptance criteria

- `--dry-run` never modifies the Caddyfile and never execs docker.
- `sync --dry-run` followed by `sync` produces exactly the previewed result.
- Exit code 0 whether or not there are pending changes (it's a preview, not a check;
  a `--check` exit-code mode can come later if CI wants it).
