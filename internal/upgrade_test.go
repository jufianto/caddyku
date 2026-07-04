package internal

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestUpgradeAssetName(t *testing.T) {
	if got := UpgradeAssetName("linux", "arm64"); got != "caddyku_linux_arm64.tar.gz" {
		t.Errorf("got %q", got)
	}
	if got := UpgradeAssetName("windows", "amd64"); got != "caddyku_windows_amd64.zip" {
		t.Errorf("got %q", got)
	}
}

func TestParseChecksums(t *testing.T) {
	sums := ParseChecksums("abc123  caddyku_linux_amd64.tar.gz\ndef456  caddyku_darwin_arm64.tar.gz\n")
	if sums["caddyku_darwin_arm64.tar.gz"] != "def456" {
		t.Errorf("got %v", sums)
	}
}

func TestVerifyChecksum(t *testing.T) {
	data := []byte("hello")
	sum := sha256.Sum256(data)
	if err := VerifyChecksum(data, hex.EncodeToString(sum[:])); err != nil {
		t.Errorf("valid checksum rejected: %v", err)
	}
	if err := VerifyChecksum(data, "deadbeef"); err == nil {
		t.Error("bad checksum accepted")
	}
}

func makeTarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0755, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func TestExtractBinary(t *testing.T) {
	archive := makeTarGz(t, map[string]string{
		"README.md": "docs",
		"caddyku":   "fake-binary",
	})
	got, err := ExtractBinary(archive, "caddyku_linux_amd64.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "fake-binary" {
		t.Errorf("got %q", got)
	}

	noBin := makeTarGz(t, map[string]string{"README.md": "docs"})
	if _, err := ExtractBinary(noBin, "caddyku_linux_amd64.tar.gz"); err == nil {
		t.Error("expected error when binary missing from archive")
	}
}

func TestReplaceExecutable(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "caddyku")
	if err := os.WriteFile(target, []byte("old"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := ReplaceExecutable(target, []byte("new")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Errorf("got %q", got)
	}
	info, _ := os.Stat(target)
	if info.Mode().Perm() != 0755 {
		t.Errorf("mode = %v, want 0755", info.Mode().Perm())
	}
}
