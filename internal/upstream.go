package internal

import (
	"net"
	"strings"
)

// UpstreamHosts returns the deduplicated host names an entry proxies to,
// taken from the upstream field or from every reverse_proxy directive in the
// body. Matchers, placeholders, unix sockets, and option braces are ignored.
func UpstreamHosts(e DomainEntry) []string {
	var args []string
	if e.Body == "" {
		args = strings.Fields(e.Upstream)
	} else {
		for _, line := range strings.Split(e.Body, "\n") {
			if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "reverse_proxy "); ok {
				args = append(args, strings.Fields(rest)...)
			}
		}
	}

	seen := map[string]bool{}
	var hosts []string
	for _, a := range args {
		h := upstreamHost(a)
		if h != "" && !seen[h] {
			seen[h] = true
			hosts = append(hosts, h)
		}
	}
	return hosts
}

// upstreamHost extracts the host from one reverse_proxy argument, or ""
// when the argument is not an upstream address.
func upstreamHost(arg string) string {
	if arg == "" {
		return ""
	}
	switch arg[0] {
	case '/', '@': // path or named matcher
		return ""
	case '{', '}', '#': // option block, placeholder, comment
		return ""
	}
	for _, scheme := range []string{"http://", "https://", "h2c://"} {
		arg = strings.TrimPrefix(arg, scheme)
	}
	if strings.HasPrefix(arg, "unix/") {
		return ""
	}
	host, _, _ := strings.Cut(arg, "/")
	host, _, _ = strings.Cut(host, ":")
	return host
}

// ExternalHost reports whether host cannot be a checkable Docker container:
// localhost, host gateways, IPs, and dotted DNS names are assumed to live
// outside caddy-net.
func ExternalHost(host string) bool {
	if host == "localhost" || host == "host.docker.internal" {
		return true
	}
	if net.ParseIP(host) != nil {
		return true
	}
	return strings.Contains(host, ".")
}
