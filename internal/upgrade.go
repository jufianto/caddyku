package internal

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const releaseAPI = "https://api.github.com/repos/jufianto/caddyku/releases/latest"

var httpClient = &http.Client{Timeout: 60 * time.Second}

type Release struct {
	TagName string         `json:"tag_name"`
	Assets  []ReleaseAsset `json:"assets"`
}

type ReleaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

// Asset returns the release asset with the given name, or nil.
func (r *Release) Asset(name string) *ReleaseAsset {
	for i := range r.Assets {
		if r.Assets[i].Name == name {
			return &r.Assets[i]
		}
	}
	return nil
}

// LatestRelease fetches the newest published release from GitHub.
func LatestRelease() (*Release, error) {
	resp, err := httpClient.Get(releaseAPI)
	if err != nil {
		return nil, fmt.Errorf("checking latest release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("checking latest release: GitHub API returned %s", resp.Status)
	}
	var rel Release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("parsing release info: %w", err)
	}
	return &rel, nil
}

// DownloadAsset fetches a release asset into memory (archives are a few MB).
func DownloadAsset(a *ReleaseAsset) ([]byte, error) {
	resp, err := httpClient.Get(a.URL)
	if err != nil {
		return nil, fmt.Errorf("downloading %s: %w", a.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading %s: %s", a.Name, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// UpgradeAssetName returns the archive name goreleaser publishes for a platform.
func UpgradeAssetName(goos, goarch string) string {
	ext := "tar.gz"
	if goos == "windows" {
		ext = "zip"
	}
	return fmt.Sprintf("caddyku_%s_%s.%s", goos, goarch, ext)
}

// ParseChecksums parses a goreleaser checksums.txt into filename -> sha256.
func ParseChecksums(data string) map[string]string {
	sums := map[string]string{}
	for _, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 {
			sums[fields[1]] = fields[0]
		}
	}
	return sums
}

// VerifyChecksum confirms data matches the expected hex-encoded sha256.
func VerifyChecksum(data []byte, expected string) error {
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != expected {
		return fmt.Errorf("checksum mismatch: got %s, want %s", got, expected)
	}
	return nil
}

// ExtractBinary pulls the caddyku executable out of a release archive.
func ExtractBinary(archive []byte, assetName string) ([]byte, error) {
	binName := "caddyku"
	if strings.HasSuffix(assetName, ".zip") {
		binName += ".exe"
		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, fmt.Errorf("reading archive: %w", err)
		}
		for _, f := range zr.File {
			if f.Name == binName {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(rc)
			}
		}
		return nil, fmt.Errorf("%s not found in %s", binName, assetName)
	}

	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("reading archive: %w", err)
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading archive: %w", err)
		}
		if hdr.Name == binName && hdr.Typeflag == tar.TypeReg {
			return io.ReadAll(tr)
		}
	}
	return nil, fmt.Errorf("%s not found in %s", binName, assetName)
}

// ReplaceExecutable atomically swaps the file at target with newBin, writing
// the replacement next to it first so the rename stays on one filesystem.
func ReplaceExecutable(target string, newBin []byte) error {
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".caddyku-upgrade-*")
	if err != nil {
		return fmt.Errorf("cannot write to %s (re-run with sudo if caddyku is in a system directory): %w", dir, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(newBin); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0755); err != nil {
		return err
	}

	if runtime.GOOS == "windows" {
		// Windows cannot overwrite a running executable, but renaming it away works.
		old := target + ".old"
		os.Remove(old)
		if err := os.Rename(target, old); err != nil {
			return err
		}
	}
	if err := os.Rename(tmpName, target); err != nil {
		return fmt.Errorf("replacing %s (re-run with sudo if caddyku is in a system directory): %w", target, err)
	}
	return nil
}
