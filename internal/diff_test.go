package internal

import (
	"strings"
	"testing"
)

func TestUnifiedDiff(t *testing.T) {
	oldContent := "a.com {\n    reverse_proxy a:8000\n}\n"
	newContent := "a.com {\n    reverse_proxy a:8080\n}\nb.com {\n    reverse_proxy b:1\n}\n"

	got := UnifiedDiff(oldContent, newContent)

	for _, want := range []string{
		" a.com {",
		"-    reverse_proxy a:8000",
		"+    reverse_proxy a:8080",
		"+b.com {",
	} {
		if !strings.Contains(got, want+"\n") {
			t.Errorf("diff missing %q:\n%s", want, got)
		}
	}
}

func TestUnifiedDiffIdentical(t *testing.T) {
	content := "a.com {\n}\n"
	got := UnifiedDiff(content, content)
	for _, line := range strings.Split(got, "\n") {
		if strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
			t.Errorf("identical content produced change %q:\n%s", line, got)
		}
	}
}
