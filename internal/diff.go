package internal

import "strings"

// UnifiedDiff returns a line-based diff between old and new content: unchanged
// lines prefixed with a space, removals with '-', additions with '+'. The
// inputs are single config files, so the whole file is shown as context.
func UnifiedDiff(oldContent, newContent string) string {
	a := strings.Split(oldContent, "\n")
	b := strings.Split(newContent, "\n")

	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				lcs[i][j] = lcs[i-1][j-1] + 1
			} else {
				lcs[i][j] = max(lcs[i-1][j], lcs[i][j-1])
			}
		}
	}

	var out []string
	i, j := len(a), len(b)
	for i > 0 || j > 0 {
		switch {
		case i > 0 && j > 0 && a[i-1] == b[j-1]:
			out = append(out, " "+a[i-1])
			i--
			j--
		case j > 0 && (i == 0 || lcs[i][j-1] >= lcs[i-1][j]):
			out = append(out, "+"+b[j-1])
			j--
		default:
			out = append(out, "-"+a[i-1])
			i--
		}
	}

	for l, r := 0, len(out)-1; l < r; l, r = l+1, r-1 {
		out[l], out[r] = out[r], out[l]
	}
	return strings.Join(out, "\n") + "\n"
}
