package internal

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

const beginPrefix = "# BEGIN caddyku:"
const endPrefix = "# END caddyku:"

func caddyfileBlock(label string, entries []DomainEntry) string {
	var sb strings.Builder
	sb.WriteString(beginPrefix + label + "\n")
	for _, e := range entries {
		sb.WriteString(e.Domain + " {\n")
		if e.Body != "" {
			sb.WriteString(indentBlock(e.Body))
		} else {
			sb.WriteString(fmt.Sprintf("    reverse_proxy %s\n", e.Upstream))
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

func ListDomains(path string) ([]string, error) {
	content, err := ReadCaddyfile(path)
	if err != nil {
		return nil, err
	}
	re := regexp.MustCompile(`(?m)^(\S+)\s*\{`)
	matches := re.FindAllStringSubmatch(content, -1)
	var domains []string
	for _, m := range matches {
		domains = append(domains, m[1])
	}
	return domains, nil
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
		sb.WriteString("    ")
		sb.WriteString(line)
		sb.WriteString("\n")
	}
	return sb.String()
}
