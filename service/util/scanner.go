package util

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type ScannedFile struct {
	RelPath       string
	AbsPath       string
	Content       string
	WasTruncated  bool
	TruncatedSize int64
	Size          int64
}

func normalizeExts(exts []string) []string {
	out := make([]string, 0, len(exts))
	seen := map[string]struct{}{}
	for _, e := range exts {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		e = strings.ToLower(e)
		if _, ok := seen[e]; ok {
			continue
		}
		seen[e] = struct{}{}
		out = append(out, e)
	}
	sort.Strings(out)
	return out
}

func extAllowed(relPath string, includeExts []string) bool {
	if len(includeExts) == 0 {
		return true
	}
	ext := strings.ToLower(filepath.Ext(relPath))
	// includeExts are normalized and sorted; linear scan is fine for small lists.
	for _, e := range includeExts {
		if e == ext {
			return true
		}
	}
	return false
}

func normalizePaths(paths []string) []string {
	out := make([]string, 0, len(paths))
	seen := map[string]struct{}{}
	for _, p := range paths {
		p = filepath.ToSlash(strings.TrimSpace(p))
		p = strings.TrimPrefix(p, "./")
		if p == "" {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func fileExcluded(relPath string, excludeFiles map[string]struct{}) bool {
	if len(excludeFiles) == 0 {
		return false
	}
	_, ok := excludeFiles[relPath]
	return ok
}

func normalizeStripList(items []string) []string {
	out := make([]string, 0, len(items))
	seen := map[string]struct{}{}
	for _, it := range items {
		it = strings.ToLower(strings.TrimSpace(it))
		if it == "" {
			continue
		}
		if _, ok := seen[it]; ok {
			continue
		}
		seen[it] = struct{}{}
		out = append(out, it)
	}
	sort.Strings(out)
	return out
}

func ScanFiles(
	repoRoot string,
	includeExts []string,
	excludeDirs []string,
	excludeFiles []string,
	maxFileBytes int64,
	globalStrip []string,
	vueStrip []string,
) ([]ScannedFile, error) {
	excludeSet := map[string]struct{}{}
	for _, d := range excludeDirs {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		excludeSet[d] = struct{}{}
	}

	includeExts = normalizeExts(includeExts)
	excludeFiles = normalizePaths(excludeFiles)
	globalStrip = normalizeStripList(globalStrip)
	vueStrip = normalizeStripList(vueStrip)
	excludeFileSet := map[string]struct{}{}
	for _, p := range excludeFiles {
		excludeFileSet[p] = struct{}{}
	}

	var files []ScannedFile
	err := filepath.WalkDir(repoRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Skip excluded directories early.
		if d.IsDir() {
			name := d.Name()
			if _, ok := excludeSet[name]; ok {
				return filepath.SkipDir
			}
			return nil
		}

		// File-level filters.
		relPath, err := filepath.Rel(repoRoot, path)
		if err != nil {
			return err
		}
		relPath = filepath.ToSlash(relPath)
		if !extAllowed(relPath, includeExts) {
			return nil
		}
		if fileExcluded(relPath, excludeFileSet) {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		size := info.Size()
		if size == 0 {
			return nil
		}

		contentBytes, readWasTruncated, truncSize, err := readTextWithLimit(path, relPath, maxFileBytes, globalStrip, vueStrip)
		if err != nil {
			return err
		}

		files = append(files, ScannedFile{
			RelPath:       relPath,
			AbsPath:       path,
			Content:       string(contentBytes),
			WasTruncated:  readWasTruncated,
			TruncatedSize: truncSize,
			Size:          size,
		})

		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].RelPath < files[j].RelPath
	})
	return files, nil
}

func readTextWithLimit(path, relPath string, maxBytes int64, globalStrip []string, vueStrip []string) ([]byte, bool, int64, error) {
	// 为了避免 prompt 过大，只读取文件前 maxBytes 字节。
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, false, 0, err
	}

	b = applyBlockStrips(relPath, b, globalStrip, vueStrip)
	if maxBytes <= 0 || int64(len(b)) <= maxBytes {
		return b, false, 0, nil
	}
	return b[:maxBytes], true, int64(len(b)), nil
}

func applyBlockStrips(relPath string, b []byte, globalStrip []string, vueStrip []string) []byte {
	ext := strings.ToLower(filepath.Ext(relPath))

	switch ext {
	case ".vue":
		// vue_strip 优先级高于 global_strip，并且 vue_strip 为空时不做任何过滤。
		if len(vueStrip) == 0 {
			return b
		}
		return stripVueBlocks(b, vueStrip)
	case ".html", ".htm":
		if len(globalStrip) == 0 {
			return b
		}
		return stripHTMLBlocks(b, globalStrip)
	default:
		return b
	}
}

func stripVueBlocks(b []byte, stripList []string) []byte {
	out := b
	for _, tag := range stripList {
		switch tag {
		case "style":
			re := regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
			out = re.ReplaceAll(out, []byte("<!-- [已按配置移除 <style> 块] -->"))
		case "script":
			re := regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
			out = re.ReplaceAll(out, []byte("<!-- [已按配置移除 <script> 块] -->"))
		case "template":
			re := regexp.MustCompile(`(?is)<template\b[^>]*>.*?</template>`)
			out = re.ReplaceAll(out, []byte("<!-- [已按配置移除 <template> 块] -->"))
		}
	}
	return out
}

func stripHTMLBlocks(b []byte, stripList []string) []byte {
	out := b
	for _, tag := range stripList {
		switch tag {
		case "style":
			re := regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
			out = re.ReplaceAll(out, []byte("<!-- [已按配置移除 <style> 块] -->"))
		case "script":
			re := regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
			out = re.ReplaceAll(out, []byte("<!-- [已按配置移除 <script> 块] -->"))
		}
	}
	return out
}
