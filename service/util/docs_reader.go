package util

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func ReadDocsConstraints(repoRoot string, docFiles []string) (string, []string, error) {
	// docs live under <repo_root>/docs/
	docsDir := filepath.Join(repoRoot, "docs")

	// Deduplicate while keeping stable output.
	seen := map[string]struct{}{}
	uniq := make([]string, 0, len(docFiles))
	for _, f := range docFiles {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if _, ok := seen[f]; ok {
			continue
		}
		seen[f] = struct{}{}
		uniq = append(uniq, f)
	}
	sort.Strings(uniq)

	var missing []string
	var sb strings.Builder
	for _, name := range uniq {
		p := filepath.Join(docsDir, name)
		b, err := os.ReadFile(p)
		if err != nil {
			missing = append(missing, name)
			continue
		}
		sb.WriteString(fmt.Sprintf("\n# ===== docs/%s =====\n", name))
		sb.Write(b)
	}

	return sb.String(), missing, nil
}
