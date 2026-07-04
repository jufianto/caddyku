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
	want := "# BEGIN caddyku:myapp\n" +
		"myapp.com {\n" +
		"\treverse_proxy myapp-backend:8080\n" +
		"}\n\n" +
		"# END caddyku:myapp\n"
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
	if !strings.Contains(got, "\treverse_proxy myapp-backend:8080") {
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
	if !strings.Contains(got, "\thandle /uploads/* {\n\t\treverse_proxy b:8080\n\t}\n") {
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

func TestRemoveDomainContent(t *testing.T) {
	// Block "myapp" holds two domains under a project label that does not
	// match either domain name.
	content := AddBlockContent("", "myapp", entries("myapp.com", "b:1", "api.myapp.com", "b:1"))

	got, removed, err := RemoveDomainContent(content, "api.myapp.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 1 || removed[0] != "api.myapp.com" {
		t.Errorf("removed = %v", removed)
	}
	if strings.Contains(got, "api.myapp.com") || !strings.Contains(got, "myapp.com {") {
		t.Errorf("wrong entry removed:\n%s", got)
	}

	// Removing the last entry drops the whole block.
	got, _, err = RemoveDomainContent(got, "myapp.com")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "caddyku:myapp") {
		t.Errorf("empty block left behind:\n%s", got)
	}

	if _, _, err := RemoveDomainContent(content, "nope.com"); err == nil {
		t.Error("expected error for unknown domain")
	}
}

func TestRemoveDomainContentTakesWWWRedirect(t *testing.T) {
	content := AddBlockContent("", "myapp", []DomainEntry{{
		Domain:      "myapp.com",
		Upstream:    "b:1",
		RedirectWWW: true,
	}})

	got, removed, err := RemoveDomainContent(content, "myapp.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 2 {
		t.Errorf("removed = %v, want domain plus its www redirect", removed)
	}
	if strings.Contains(got, "www.myapp.com") {
		t.Errorf("generated www redirect left behind:\n%s", got)
	}
}

func TestDomainOwner(t *testing.T) {
	content := AddBlockContent("", "myapp", entries("myapp.com", "b:1"))

	if owner := DomainOwner(content, "myapp.com", ""); owner != "myapp" {
		t.Errorf("got %q, want myapp", owner)
	}
	if owner := DomainOwner(content, "myapp.com", "myapp"); owner != "" {
		t.Errorf("own label must be excluded, got %q", owner)
	}
	if owner := DomainOwner(content, "other.com", ""); owner != "" {
		t.Errorf("unknown domain, got %q", owner)
	}
}

func TestFindDuplicateDomain(t *testing.T) {
	if err := FindDuplicateDomain(map[string][]DomainEntry{
		"a": entries("a.com", "a:1"),
		"b": entries("b.com", "b:1"),
	}); err != nil {
		t.Errorf("no duplicates, got %v", err)
	}

	err := FindDuplicateDomain(map[string][]DomainEntry{
		"a": entries("shared.com", "a:1"),
		"b": entries("shared.com", "b:1"),
	})
	if err == nil || !strings.Contains(err.Error(), "shared.com") {
		t.Errorf("expected duplicate error naming the domain, got %v", err)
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

func TestParseManagedBlocksRoundTrip(t *testing.T) {
	unmanaged := "hand.example.com {\n    respond \"hi\"\n}\n"
	content := AddBlockContent(unmanaged, "myapp", entries("myapp.com", "myapp-backend:8080", "api.myapp.com", "myapp-backend:8080"))
	content = AddBlockContent(content, "custom", []DomainEntry{{
		Domain: "custom.com",
		Body:   "handle /uploads/* {\n    reverse_proxy files:9000\n}\nreverse_proxy app:3000",
	}})

	blocks := ParseManagedBlocks(content)
	if len(blocks) != 2 {
		t.Fatalf("got %d blocks, want 2 (unmanaged content must be ignored): %+v", len(blocks), blocks)
	}

	myapp := blocks[0]
	if myapp.Label != "myapp" || len(myapp.Entries) != 2 {
		t.Fatalf("unexpected first block: %+v", myapp)
	}
	if myapp.Entries[0].Domain != "myapp.com" || myapp.Entries[0].Upstream != "myapp-backend:8080" {
		t.Errorf("unexpected entry: %+v", myapp.Entries[0])
	}
	if myapp.Entries[0].Body != "" {
		t.Errorf("plain upstream entry should have no body: %+v", myapp.Entries[0])
	}

	custom := blocks[1]
	if len(custom.Entries) != 1 {
		t.Fatalf("unexpected custom block: %+v", custom)
	}
	e := custom.Entries[0]
	if e.Body == "" {
		t.Error("custom entry lost its body")
	}
	if e.Upstream != "files:9000" {
		t.Errorf("best-effort upstream: got %q, want files:9000", e.Upstream)
	}
}

func TestParseManagedBlocksEmpty(t *testing.T) {
	if blocks := ParseManagedBlocks(""); len(blocks) != 0 {
		t.Errorf("expected no blocks, got %+v", blocks)
	}
	if blocks := ParseManagedBlocks("plain.com {\n    respond \"x\"\n}\n"); len(blocks) != 0 {
		t.Errorf("unmanaged-only content should yield no blocks, got %+v", blocks)
	}
}

func TestUnmanagedDomains(t *testing.T) {
	unmanaged := "hand.example.com {\n    respond \"hi\"\n}\n"
	content := AddBlockContent(unmanaged, "myapp", entries("myapp.com", "b:8080"))

	got := UnmanagedDomains(content)
	if len(got) != 1 || got[0] != "hand.example.com" {
		t.Errorf("got %v, want [hand.example.com]", got)
	}

	if got := UnmanagedDomains(AddBlockContent("", "myapp", entries("myapp.com", "b:8080"))); len(got) != 0 {
		t.Errorf("managed-only content should yield none, got %v", got)
	}
}

func TestUnmanagedDomainsComplexConfig(t *testing.T) {
	content := `{
	email admin@example.com
}

(logging) {
	log {
		output stdout
	}
}

a.com, www.a.com {
	import logging
	reverse_proxy a:8080
}
`
	got := UnmanagedDomains(content)
	want := []string{"a.com", "www.a.com"}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got %v, want %v (global block and snippet must be excluded)", got, want)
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
