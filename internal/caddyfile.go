package internal

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

const beginPrefix = "# BEGIN caddyku:"
const endPrefix = "# END caddyku:"

func caddyfileBlock(label string, entries []DomainEntry) string {
	var sb strings.Builder
	sb.WriteString(beginPrefix + label + "\n")
	for _, e := range entries {
		if e.RedirectWWW {
			sb.WriteString("www." + e.Domain + " {\n")
			sb.WriteString(fmt.Sprintf("\tredir https://%s{uri} 308\n", e.Domain))
			sb.WriteString("}\n\n")
		}
		sb.WriteString(e.Domain + " {\n")
		if e.Body != "" {
			sb.WriteString(indentBlock(e.Body))
		} else {
			if e.BasicAuth != nil {
				sb.WriteString("\tbasic_auth {\n")
				sb.WriteString(fmt.Sprintf("\t\t%s %s\n", e.BasicAuth.User, e.BasicAuth.Hash))
				sb.WriteString("\t}\n")
			}
			sb.WriteString(fmt.Sprintf("\treverse_proxy %s\n", e.Upstream))
		}
		sb.WriteString("}\n\n")
	}
	sb.WriteString(endPrefix + label + "\n")
	return sb.String()
}

func ReadCaddyfile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(data), nil
}

func WriteCaddyfile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

// AddBlockContent returns content with the managed block for label added or replaced.
func AddBlockContent(content, label string, entries []DomainEntry) string {
	begin := beginPrefix + label
	if strings.Contains(content, begin) {
		return replaceBlock(content, label, entries)
	}
	return appendBlock(content, label, entries)
}

// RemoveBlockContent returns content with the managed block for label removed.
func RemoveBlockContent(content, label string) (string, error) {
	begin := beginPrefix + label
	if !strings.Contains(content, begin) {
		return "", fmt.Errorf("no managed block found for label %q", label)
	}
	return deleteBlock(content, label), nil
}

// DomainOwner returns the label of the managed block that declares domain,
// ignoring excludeLabel (the block about to be rewritten), or "".
func DomainOwner(content, domain, excludeLabel string) string {
	for _, b := range ParseManagedBlocks(content) {
		if b.Label == excludeLabel {
			continue
		}
		for _, e := range b.Entries {
			if e.Domain == domain {
				return b.Label
			}
		}
	}
	return ""
}

// FindDuplicateDomain reports the first domain declared by two projects, so
// sync can fail with a useful message instead of a caddy validation error.
func FindDuplicateDomain(blocks map[string][]DomainEntry) error {
	labels := make([]string, 0, len(blocks))
	for label := range blocks {
		labels = append(labels, label)
	}
	sort.Strings(labels)

	owner := map[string]string{}
	for _, label := range labels {
		for _, e := range blocks[label] {
			if prev, ok := owner[e.Domain]; ok {
				return fmt.Errorf("domain %q is declared by both %q and %q; remove it from one caddyku.yaml", e.Domain, prev, label)
			}
			owner[e.Domain] = label
		}
	}
	return nil
}

// RemoveDomainContent removes the entry for domain from whichever managed
// block declares it, whatever the block's label. If it was the block's last
// entry the whole block goes, and a www redirect generated for the domain is
// removed with it. Returns the new content and the site addresses removed.
func RemoveDomainContent(content, domain string) (string, []string, error) {
	wwwRedirect := fmt.Sprintf("redir https://%s{uri} 308", domain)
	for _, b := range ParseManagedBlocks(content) {
		var remaining []DomainEntry
		var removed []string
		for _, e := range b.Entries {
			if e.Domain == domain || (e.Domain == "www."+domain && strings.TrimSpace(e.Body) == wwwRedirect) {
				removed = append(removed, e.Domain)
				continue
			}
			remaining = append(remaining, e)
		}
		if len(removed) == 0 {
			continue
		}
		if len(remaining) == 0 {
			out, err := RemoveBlockContent(content, b.Label)
			return out, removed, err
		}
		return AddBlockContent(content, b.Label, remaining), removed, nil
	}
	return "", nil, fmt.Errorf("domain %q not found in any managed block", domain)
}

// SyncBlocksContent returns content with managed blocks matching exactly the
// given set: stale blocks removed, existing ones replaced, new ones appended.
// Unmanaged content is left untouched.
func SyncBlocksContent(content string, blocks map[string][]DomainEntry) string {
	existingLabels := findBlockLabels(content)
	for _, label := range existingLabels {
		if _, ok := blocks[label]; !ok {
			content = deleteBlock(content, label)
		}
	}

	for label, entries := range blocks {
		begin := beginPrefix + label
		if strings.Contains(content, begin) {
			content = replaceBlock(content, label, entries)
		} else {
			content = appendBlock(content, label, entries)
		}
	}

	return content
}

func appendBlock(content, label string, entries []DomainEntry) string {
	if len(content) > 0 && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if len(content) > 0 {
		content += "\n"
	}
	return content + caddyfileBlock(label, entries)
}

// BlockLabelAtLine returns the label of the managed block containing the given
// 1-indexed line, or "" if the line is outside any managed block. Used to name
// the offending block when caddy validate reports an error line.
func BlockLabelAtLine(content string, line int) string {
	current := ""
	for i, l := range strings.Split(content, "\n") {
		if strings.HasPrefix(l, beginPrefix) {
			current = strings.TrimSpace(strings.TrimPrefix(l, beginPrefix))
		}
		if i+1 == line {
			return current
		}
		if strings.HasPrefix(l, endPrefix) {
			current = ""
		}
	}
	return ""
}

// unmanagedSiteRe matches a site block opener at column 0, including
// multi-address sites ("a.com, b.com {"). Snippet definitions ("(name) {"),
// the global options block ("{"), and comments are excluded.
var unmanagedSiteRe = regexp.MustCompile(`^([^\s#({][^{]*)\{\s*$`)

// UnmanagedDomains returns site addresses defined outside any managed block,
// so listings can reflect the whole Caddyfile.
func UnmanagedDomains(content string) []string {
	for _, label := range findBlockLabels(content) {
		content = deleteBlock(content, label)
	}
	var domains []string
	for _, line := range strings.Split(content, "\n") {
		m := unmanagedSiteRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		for _, addr := range strings.Split(m[1], ",") {
			if addr = strings.TrimSpace(addr); addr != "" {
				domains = append(domains, addr)
			}
		}
	}
	return domains
}

// ManagedBlock is one caddyku-managed section of the Caddyfile.
type ManagedBlock struct {
	Label   string
	Entries []DomainEntry
}

var siteStartRe = regexp.MustCompile(`^(\S+)\s*\{\s*$`)

// ParseManagedBlocks parses the caddyku-managed sections out of Caddyfile
// content. An entry that is exactly one reverse_proxy directive gets only
// Upstream set; anything else keeps its raw Body, plus a best-effort Upstream
// from the first reverse_proxy directive found so callers can health-check it.
func ParseManagedBlocks(content string) []ManagedBlock {
	lines := strings.Split(content, "\n")
	var blocks []ManagedBlock
	for i := 0; i < len(lines); {
		label, ok := strings.CutPrefix(lines[i], beginPrefix)
		if !ok {
			i++
			continue
		}
		block := ManagedBlock{Label: strings.TrimSpace(label)}
		i++
		for i < len(lines) && !strings.HasPrefix(lines[i], endPrefix) {
			m := siteStartRe.FindStringSubmatch(lines[i])
			if m == nil {
				i++
				continue
			}
			i++
			start := i
			for i < len(lines) && lines[i] != "}" {
				i++
			}
			block.Entries = append(block.Entries, parseEntry(m[1], lines[start:i]))
			if i < len(lines) {
				i++ // skip the closing }
			}
		}
		blocks = append(blocks, block)
	}
	return blocks
}

func parseEntry(domain string, bodyLines []string) DomainEntry {
	entry := DomainEntry{Domain: domain}

	var directives []string
	for _, l := range bodyLines {
		if strings.TrimSpace(l) != "" {
			directives = append(directives, strings.TrimSpace(l))
		}
	}

	if len(directives) == 1 {
		if up, ok := strings.CutPrefix(directives[0], "reverse_proxy "); ok {
			entry.Upstream = strings.TrimSpace(up)
			return entry
		}
	}

	dedented := make([]string, len(bodyLines))
	for i, l := range bodyLines {
		if rest, ok := strings.CutPrefix(l, "\t"); ok {
			dedented[i] = rest
		} else {
			dedented[i] = strings.TrimPrefix(l, "    ")
		}
	}
	entry.Body = strings.Join(dedented, "\n")

	for _, d := range directives {
		if up, ok := strings.CutPrefix(d, "reverse_proxy "); ok {
			entry.Upstream = strings.Fields(up)[0]
			break
		}
	}
	return entry
}

func replaceBlock(content, label string, entries []DomainEntry) string {
	begin := beginPrefix + label
	end := endPrefix + label
	startIdx := strings.Index(content, begin)
	endIdx := strings.Index(content, end)
	if startIdx == -1 || endIdx == -1 {
		return content
	}
	endIdx += len(end)
	if endIdx < len(content) && content[endIdx] == '\n' {
		endIdx++
	}
	return content[:startIdx] + caddyfileBlock(label, entries) + content[endIdx:]
}

func deleteBlock(content, label string) string {
	begin := beginPrefix + label
	end := endPrefix + label
	startIdx := strings.Index(content, begin)
	endIdx := strings.Index(content, end)
	if startIdx == -1 || endIdx == -1 {
		return content
	}
	endIdx += len(end)
	if endIdx < len(content) && content[endIdx] == '\n' {
		endIdx++
	}
	if startIdx > 0 && content[startIdx-1] == '\n' {
		startIdx--
	}
	return content[:startIdx] + content[endIdx:]
}

func findBlockLabels(content string) []string {
	re := regexp.MustCompile(`(?m)^# BEGIN caddyku:(.+)$`)
	matches := re.FindAllStringSubmatch(content, -1)
	var labels []string
	for _, m := range matches {
		labels = append(labels, strings.TrimSpace(m[1]))
	}
	return labels
}

// indentBlock nests body one level deeper. Leading indentation is normalized
// to tabs (4 spaces = 1 level) so the result satisfies caddy fmt.
func indentBlock(body string) string {
	body = strings.Trim(body, "\n")
	if body == "" {
		return ""
	}

	var sb strings.Builder
	for _, line := range strings.Split(body, "\n") {
		if strings.TrimSpace(line) == "" {
			sb.WriteString("\n")
			continue
		}
		depth := 1
		for {
			if rest, ok := strings.CutPrefix(line, "\t"); ok {
				depth++
				line = rest
				continue
			}
			if rest, ok := strings.CutPrefix(line, "    "); ok {
				depth++
				line = rest
				continue
			}
			break
		}
		sb.WriteString(strings.Repeat("\t", depth))
		sb.WriteString(strings.TrimLeft(line, " "))
		sb.WriteString("\n")
	}
	return sb.String()
}
