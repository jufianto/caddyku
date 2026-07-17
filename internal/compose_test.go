package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// writeFile is a small test helper for dropping fixture files into a temp dir.
func writeFile(t *testing.T, path, content string) error {
	t.Helper()
	return os.WriteFile(path, []byte(content), 0644)
}

// readCompose reads a patched compose file back into a generic map for assertions.
func readCompose(t *testing.T, path string) map[string]interface{} {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read patched compose: %v", err)
	}
	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		t.Fatalf("parse patched compose: %v", err)
	}
	return raw
}

func service(t *testing.T, raw map[string]interface{}, name string) map[string]interface{} {
	t.Helper()
	services, ok := raw["services"].(map[string]interface{})
	if !ok {
		t.Fatalf("no services map in patched compose")
	}
	svc, ok := services[name].(map[string]interface{})
	if !ok {
		t.Fatalf("service %q not found in patched compose", name)
	}
	return svc
}

const basicCompose = `services:
  web:
    image: myapp:latest
    ports:
      - "8080:8080"
`

func TestPatchAppComposeAddsNetworkAndContainer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "docker-compose.yml")
	if err := writeFile(t, path, basicCompose); err != nil {
		t.Fatal(err)
	}

	got, err := PatchAppCompose(path, "web", "myapp-web", false)
	if err != nil {
		t.Fatalf("PatchAppCompose: %v", err)
	}
	if got != "myapp-web" {
		t.Errorf("returned container name = %q, want %q", got, "myapp-web")
	}

	raw := readCompose(t, path)
	svc := service(t, raw, "web")

	if svc["container_name"] != "myapp-web" {
		t.Errorf("container_name = %v, want myapp-web", svc["container_name"])
	}
	nets := toStringSlice(svc["networks"])
	if !contains(nets, "caddy-net") || !contains(nets, "default") {
		t.Errorf("service networks = %v, want both caddy-net and default", nets)
	}

	topNets, ok := raw["networks"].(map[string]interface{})
	if !ok {
		t.Fatalf("no top-level networks after patch")
	}
	caddyNet, ok := topNets["caddy-net"].(map[string]interface{})
	if !ok {
		t.Fatalf("caddy-net not declared at top level")
	}
	if caddyNet["external"] != true || caddyNet["name"] != "caddy-net" {
		t.Errorf("caddy-net network = %v, want external:true name:caddy-net", caddyNet)
	}
}

func TestPatchAppComposeContainerNameConflict(t *testing.T) {
	const withName = `services:
  web:
    image: myapp:latest
    container_name: existing-name
`
	path := filepath.Join(t.TempDir(), "docker-compose.yml")
	if err := writeFile(t, path, withName); err != nil {
		t.Fatal(err)
	}

	// Without force, a different requested name is refused and the existing one kept.
	if _, err := PatchAppCompose(path, "web", "new-name", false); err == nil || !strings.Contains(err.Error(), "force-container") {
		t.Errorf("conflict without force: got %v, want a --force-container error", err)
	}

	// With force, the new name wins.
	got, err := PatchAppCompose(path, "web", "new-name", true)
	if err != nil {
		t.Fatalf("PatchAppCompose with force: %v", err)
	}
	if got != "new-name" {
		t.Errorf("forced container name = %q, want new-name", got)
	}
	if service(t, readCompose(t, path), "web")["container_name"] != "new-name" {
		t.Errorf("container_name was not overwritten with force")
	}
}

func TestPatchAppComposeErrors(t *testing.T) {
	dir := t.TempDir()

	// Missing service.
	path := filepath.Join(dir, "a.yml")
	if err := writeFile(t, path, basicCompose); err != nil {
		t.Fatal(err)
	}
	if _, err := PatchAppCompose(path, "nope", "", false); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("missing service: got %v, want a 'not found' error", err)
	}

	// No services key.
	noSvc := filepath.Join(dir, "b.yml")
	if err := writeFile(t, noSvc, "version: \"3\"\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := PatchAppCompose(noSvc, "web", "", false); err == nil || !strings.Contains(err.Error(), "no services") {
		t.Errorf("no services: got %v, want a 'no services' error", err)
	}

	// Missing file.
	if _, err := PatchAppCompose(filepath.Join(dir, "missing.yml"), "web", "", false); err == nil || !strings.Contains(err.Error(), "reading") {
		t.Errorf("missing file: got %v, want a 'reading' error", err)
	}
}
