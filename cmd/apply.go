package cmd

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/jufianto/caddyku/internal"
)

// applyCaddyfile writes newContent to the Caddyfile, validates it inside the
// caddy container, optionally reloads, and restores oldContent if validation
// or reload fails — so a bad block can never be left on disk.
func applyCaddyfile(oldContent, newContent string, reload bool) error {
	cf := caddyfilePath()

	if newContent == oldContent {
		fmt.Println("Caddyfile already up to date.")
		return nil
	}

	if err := internal.WriteCaddyfile(cf, newContent); err != nil {
		return err
	}

	if !caddyProxyRunning() {
		fmt.Println("warning: caddy proxy is not running; Caddyfile written without validation or reload")
		return nil
	}

	if out, err := validateCaddyConfig(); err != nil {
		if rerr := internal.WriteCaddyfile(cf, oldContent); rerr != nil {
			return fmt.Errorf("Caddyfile validation failed:\n%s\nAND restoring the previous Caddyfile failed: %v\nrecover manually at %s", strings.TrimSpace(out), rerr, cf)
		}
		msg := "Caddyfile validation failed; previous Caddyfile restored"
		if label := failingBlockLabel(out, newContent); label != "" {
			msg = fmt.Sprintf("%s (error is inside block %q)", msg, label)
		}
		return fmt.Errorf("%s:\n%s", msg, strings.TrimSpace(out))
	}

	if !reload {
		return nil
	}

	if err := reloadCaddy(); err != nil {
		if rerr := internal.WriteCaddyfile(cf, oldContent); rerr != nil {
			return fmt.Errorf("%v\nAND restoring the previous Caddyfile failed: %v\nrecover manually at %s", err, rerr, cf)
		}
		return fmt.Errorf("%v\nprevious Caddyfile restored; Caddy is still serving the old config", err)
	}
	return nil
}

func caddyProxyRunning() bool {
	cmd := exec.Command("docker", "compose", "ps", "--status", "running", "-q", caddyService)
	cmd.Dir = proxyDir
	out, err := cmd.Output()
	return err == nil && len(bytes.TrimSpace(out)) > 0
}

func validateCaddyConfig() (string, error) {
	cmd := exec.Command("docker", "compose", "exec", "-T", caddyService, "caddy", "validate", "--config", "/etc/caddy/Caddyfile")
	cmd.Dir = proxyDir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

var caddyErrLineRe = regexp.MustCompile(`Caddyfile:(\d+)`)

func failingBlockLabel(validateOutput, content string) string {
	m := caddyErrLineRe.FindStringSubmatch(validateOutput)
	if m == nil {
		return ""
	}
	line, err := strconv.Atoi(m[1])
	if err != nil {
		return ""
	}
	return internal.BlockLabelAtLine(content, line)
}
