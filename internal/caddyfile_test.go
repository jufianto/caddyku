package internal

import (
	"strings"
	"testing"
)

func entries(pairs ...string) []DomainEntry {
	var out []DomainEntry
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, DomainEntry{Domain: pairs[i], Upstream: pairs[i+1]})
	}
	return out
}

func TestAddBlockContentAppendsNewBlock(t *testing.T) {
	got := AddBlockContent("", "myapp", entries("myapp.com", "myapp-backend:8080"))
	want := `# BEGIN caddyku:myapp
myapp.com {
    reverse_proxy myapp-backend:8080
}

# END caddyku:myapp
`
	if got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestAddBlockContentReplacesExistingBlock(t *testing.T) {
	content := AddBlockContent("", "myapp", entries("myapp.com", "myapp-backend:8000"))
	got := AddBlockContent(content, "myapp", entries("myapp.com", "myapp-backend:8080"))

	if strings.Contains(got, "8000") {
		t.Errorf("old upstream still present:\n%s", got)
	}
	if !strings.Contains(got, "reverse_proxy myapp-backend:8080") {
		t.Errorf("new upstream missing:\n%s", got)
	}
	if strings.Count(got, "# BEGIN caddyku:myapp") != 1 {
		t.Errorf("block duplicated:\n%s", got)
	}
}

func TestAddBlockContentPreservesUnmanagedContent(t *testing.T) {
	unmanaged := "hand.example.com {\n    respond \"hi\"\n}\n"
	got := AddBlockContent(unmanaged, "myapp", entries("myapp.com", "b:8080"))
	if !strings.HasPrefix(got, unmanaged) {
		t.Errorf("unmanaged content not preserved:\n%s", got)
	}
}

func TestAddBlockContentUsesBodyWhenSet(t *testing.T) {
	got := AddBlockContent("", "myapp", []DomainEntry{{
		Domain: "myapp.com",
		Body:   "handle /uploads/* {\n    reverse_proxy b:8080\n}",
	}})
	if !strings.Contains(got, "    handle /uploads/* {\n        reverse_proxy b:8080\n    }\n") {
		t.Errorf("body not indented as expected:\n%s", got)
	}
}

func TestRemoveBlockContent(t *testing.T) {
	content := AddBlockContent("", "a", entries("a.com", "a:1"))
	content = AddBlockContent(content, "b", entries("b.com", "b:2"))

	got, err := RemoveBlockContent(content, "a")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "a.com") {
		t.Errorf("removed block still present:\n%s", got)
	}
	if !strings.Contains(got, "b.com") {
		t.Errorf("other block was removed:\n%s", got)
	}

	if _, err := RemoveBlockContent(content, "missing"); err == nil {
		t.Error("expected error for missing label")
	}
}

func TestSyncBlocksContent(t *testing.T) {
	unmanaged := "hand.example.com {\n    respond \"hi\"\n}\n"
	content := AddBlockContent(unmanaged, "stale", entries("stale.com", "s:1"))
	content = AddBlockContent(content, "kept", entries("kept.com", "k:1"))

	got := SyncBlocksContent(content, map[string][]DomainEntry{
		"kept": entries("kept.com", "k:2"),
		"new":  entries("new.com", "n:1"),
	})

	if strings.Contains(got, "stale.com") {
		t.Errorf("stale block not removed:\n%s", got)
	}
	if !strings.Contains(got, "reverse_proxy k:2") {
		t.Errorf("kept block not updated:\n%s", got)
	}
	if !strings.Contains(got, "new.com") {
		t.Errorf("new block not added:\n%s", got)
	}
	if !strings.Contains(got, "hand.example.com") {
		t.Errorf("unmanaged content lost:\n%s", got)
	}
}

func TestSyncBlocksContentIsIdempotent(t *testing.T) {
	blocks := map[string][]DomainEntry{"app": entries("app.com", "a:1")}
	once := SyncBlocksContent("", blocks)
	twice := SyncBlocksContent(once, blocks)
	if once != twice {
		t.Errorf("not idempotent:\nonce:\n%q\ntwice:\n%q", once, twice)
	}
}

func TestBlockLabelAtLine(t *testing.T) {
	content := "outside {\n}\n" + AddBlockContent("", "myapp", entries("myapp.com", "b:8080"))
	// Line 1-2: unmanaged. Line 3: BEGIN. Line 4: myapp.com {.
	if got := BlockLabelAtLine(content, 1); got != "" {
		t.Errorf("line 1: got %q, want empty", got)
	}
	if got := BlockLabelAtLine(content, 4); got != "myapp" {
		t.Errorf("line 4: got %q, want myapp", got)
	}
	if got := BlockLabelAtLine(content, 9999); got != "" {
		t.Errorf("out of range: got %q, want empty", got)
	}
}
