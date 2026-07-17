package internal

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAppConfigRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "caddyku.yaml")
	want := &AppConfig{
		Compose:   "docker-compose.yml",
		Service:   "web",
		Container: "myapp-web",
		Domains: []DomainEntry{
			{Domain: "myapp.com", Upstream: "myapp-web:8080", RedirectWWW: true},
			{Domain: "api.myapp.com", Body: "reverse_proxy api:9000"},
		},
	}

	if err := WriteAppConfig(path, want); err != nil {
		t.Fatalf("WriteAppConfig: %v", err)
	}

	got, err := ReadAppConfig(path)
	if err != nil {
		t.Fatalf("ReadAppConfig: %v", err)
	}

	if got.Compose != want.Compose || got.Service != want.Service || got.Container != want.Container {
		t.Errorf("top-level mismatch: got %+v want %+v", got, want)
	}
	if len(got.Domains) != len(want.Domains) {
		t.Fatalf("got %d domains, want %d", len(got.Domains), len(want.Domains))
	}
	if got.Domains[0] != want.Domains[0] || got.Domains[1] != want.Domains[1] {
		t.Errorf("domains mismatch:\n got %+v\nwant %+v", got.Domains, want.Domains)
	}
}

func TestParseConfigValidatesAfterRead(t *testing.T) {
	dir := t.TempDir()

	// Valid config parses.
	valid := filepath.Join(dir, "valid.yaml")
	if err := WriteAppConfig(valid, &AppConfig{
		Domains: []DomainEntry{{Domain: "ok.com", Upstream: "web:80"}},
	}); err != nil {
		t.Fatalf("write valid: %v", err)
	}
	if _, err := ParseConfig(valid); err != nil {
		t.Errorf("ParseConfig on valid config: %v", err)
	}

	// A config that reads fine but fails validation surfaces the validation error.
	noDomains := filepath.Join(dir, "empty.yaml")
	if err := WriteAppConfig(noDomains, &AppConfig{}); err != nil {
		t.Fatalf("write empty: %v", err)
	}
	if _, err := ParseConfig(noDomains); err == nil || !strings.Contains(err.Error(), "no domains") {
		t.Errorf("ParseConfig on no-domains config: got %v, want a 'no domains' error", err)
	}
}

func TestReadAppConfigErrors(t *testing.T) {
	if _, err := ReadAppConfig(filepath.Join(t.TempDir(), "missing.yaml")); err == nil || !strings.Contains(err.Error(), "reading config") {
		t.Errorf("missing file: got %v, want a 'reading config' error", err)
	}

	bad := filepath.Join(t.TempDir(), "bad.yaml")
	if err := writeFile(t, bad, "domains: [this is: not valid"); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadAppConfig(bad); err == nil || !strings.Contains(err.Error(), "parsing config") {
		t.Errorf("invalid yaml: got %v, want a 'parsing config' error", err)
	}
}
