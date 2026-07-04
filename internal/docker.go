package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// CaddyNetwork is the shared Docker network all proxied apps join.
const CaddyNetwork = "caddy-net"

func runDocker(args ...string) (string, error) {
	cmd := exec.Command("docker", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("docker %s: %v: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// ComposeRunningID returns the container ID of the service if it is running
// in the given compose project dir, or "" if it is not.
func ComposeRunningID(dir, service string) (string, error) {
	cmd := exec.Command("docker", "compose", "ps", "--status", "running", "-q", service)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("docker compose ps: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	id, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return id, nil
}

// ContainerName resolves a container ID to its name.
func ContainerName(id string) (string, error) {
	out, err := runDocker("inspect", "--format", "{{.Name}}", id)
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(strings.TrimSpace(out), "/"), nil
}

// RunningContainerNames returns the names of all running containers.
func RunningContainerNames() (map[string]bool, error) {
	out, err := runDocker("ps", "--format", "{{.Names}}")
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, name := range strings.Fields(out) {
		names[name] = true
	}
	return names, nil
}

// NetworkContainerNames returns the names of containers attached to the
// network. The second return value is false if the network does not exist.
func NetworkContainerNames(network string) (map[string]bool, bool, error) {
	cmd := exec.Command("docker", "network", "inspect", "--format", "{{json .Containers}}", network)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := stderr.String()
		if strings.Contains(msg, "not found") || strings.Contains(msg, "No such network") {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("docker network inspect: %v: %s", err, strings.TrimSpace(msg))
	}
	var containers map[string]struct {
		Name string `json:"Name"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(out), &containers); err != nil {
		return nil, false, fmt.Errorf("parsing docker network inspect output: %w", err)
	}
	names := map[string]bool{}
	for _, c := range containers {
		names[c.Name] = true
	}
	return names, true, nil
}
