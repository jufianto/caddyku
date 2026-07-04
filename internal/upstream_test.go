package internal

import (
	"reflect"
	"testing"
)

func TestUpstreamHosts(t *testing.T) {
	cases := []struct {
		name  string
		entry DomainEntry
		want  []string
	}{
		{
			"plain upstream",
			DomainEntry{Upstream: "myapp-backend:8080"},
			[]string{"myapp-backend"},
		},
		{
			"load balanced upstreams",
			DomainEntry{Upstream: "a:8080 b:8080"},
			[]string{"a", "b"},
		},
		{
			"body with matcher, options, and several routes",
			DomainEntry{Body: `handle /uploads/* {
    reverse_proxy files:9000
}
reverse_proxy /api/* backend:8080 {
    header_up X-Real-IP {remote_host}
}
reverse_proxy https://api.external.com`},
			[]string{"files", "backend", "api.external.com"},
		},
		{
			"scheme and port stripped",
			DomainEntry{Upstream: "https://api.example.com:8443"},
			[]string{"api.example.com"},
		},
		{
			"unix socket and placeholder ignored",
			DomainEntry{Body: "reverse_proxy unix//run/app.sock {env.BACKEND}"},
			nil,
		},
		{
			"body without reverse_proxy",
			DomainEntry{Body: "respond \"hi\""},
			nil,
		},
	}
	for _, tc := range cases {
		if got := UpstreamHosts(tc.entry); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestExternalHost(t *testing.T) {
	for host, want := range map[string]bool{
		"myapp-backend":        false,
		"localhost":            true,
		"host.docker.internal": true,
		"192.168.1.10":         true,
		"api.example.com":      true,
	} {
		if got := ExternalHost(host); got != want {
			t.Errorf("ExternalHost(%q) = %v, want %v", host, got, want)
		}
	}
}
