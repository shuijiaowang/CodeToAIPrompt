package services

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"service/config"
	"service/util"
)

type GeneratePromptRequest struct {
	RepoRoot     string
	TaskPrompt   string
	MaxFileBytes int64

	// OutputDir 覆盖默认的输出目录。
	// 如果是相对路径，则会被认为是相对于 repo_root 的子目录。
	OutputDir string

	Extensions []string
}

type GeneratePromptResponse struct {
	OutputPath string `json:"output_path"`
	Content    string `json:"content"`
	FilesCount int    `json:"files_count"`
}

func GeneratePrompt(ctx context.Context, req GeneratePromptRequest, cfg config.Config) (GeneratePromptResponse, error) {
	_ = ctx

	// 参数优先级：
	// 默认值 < config.json < API 传参
	if strings.TrimSpace(req.RepoRoot) == "" {
		req.RepoRoot = cfg.RepoRoot
	}
	if strings.TrimSpace(req.TaskPrompt) == "" {
		req.TaskPrompt = cfg.TaskPrompt
	}

	req.RepoRoot = strings.TrimSpace(req.RepoRoot)
	if req.RepoRoot == "" {
		return GeneratePromptResponse{}, fmt.Errorf("repo_root 为必填项")
	}
	repoRootAbs, err := filepath.Abs(req.RepoRoot)
	if err != nil {
		return GeneratePromptResponse{}, fmt.Errorf("解析 repo_root 失败: %w", err)
	}

	taskPrompt := strings.TrimSpace(req.TaskPrompt)
	if taskPrompt == "" {
		return GeneratePromptResponse{}, fmt.Errorf("task_prompt 为必填项")
	}

	maxFileBytes := cfg.MaxFileBytes
	if req.MaxFileBytes > 0 {
		maxFileBytes = req.MaxFileBytes
	}

	extensions := req.Extensions
	if len(extensions) == 0 {
		extensions = cfg.IncludeExtensions
	}

	outDir := ""
	if strings.TrimSpace(req.OutputDir) != "" {
		outDir = strings.TrimSpace(req.OutputDir)
		if !filepath.IsAbs(outDir) {
			outDir = filepath.Join(repoRootAbs, outDir)
		}
	} else {
		outDir = filepath.Join(repoRootAbs, cfg.OutputDirName)
	}

	// 确保输出目录存在（不存在则创建）。
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return GeneratePromptResponse{}, fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 1）构建「使用约束」区域：读取 docs/*.txt 中的约束说明。
	docsText, missingDocs, err := util.ReadDocsConstraints(repoRootAbs, cfg.DocFiles)
	if err != nil {
		return GeneratePromptResponse{}, fmt.Errorf("读取 docs 文档失败: %w", err)
	}
	if len(missingDocs) > 0 {
		docsText += "\n# 注意：以下 docs 文件未读取到（将缺失约束内容）\n"
		for _, m := range missingDocs {
			docsText += "- " + m + "\n"
		}
	}

	// 2）构建「代码区域」：扫描仓库（排除目录/文件 + 限制扩展名 + 限制单文件长度）。
	// 排除目录在配置的基础上，再额外排除输出目录名本身，避免输出文件被再次读入（自举）。
	excludeDirs := append([]string{}, cfg.ExcludeDirs...)
	excludeDirs = append(excludeDirs, filepath.Base(outDir))

	files, err := util.ScanFiles(repoRootAbs, extensions, excludeDirs, cfg.ExcludeFiles, maxFileBytes, cfg.GlobalStrip, cfg.VueStrip)
	if err != nil {
		return GeneratePromptResponse{}, fmt.Errorf("扫描代码文件失败: %w", err)
	}

	// 3）生成最终的 Prompt 文本内容。
	overviewText := buildOverviewText(repoRootAbs)
	promptText := buildPromptText(taskPrompt, docsText, overviewText, files)

	// 4）将 Prompt 文本写入 ask_ai_xxx.txt 文件。
	ts := time.Now().Format("20060102_150405")
	outName := fmt.Sprintf("ask_ai_%s.txt", ts)
	outPath := filepath.Join(outDir, outName)

	if err := os.WriteFile(outPath, []byte(promptText), 0o644); err != nil {
		return GeneratePromptResponse{}, fmt.Errorf("写入输出文件失败: %w", err)
	}

	return GeneratePromptResponse{
		OutputPath: outPath,
		Content:    promptText,
		FilesCount: len(files),
	}, nil
}

func buildOverviewText(repoRootAbs string) string {
	// 最小实现：用目录名做项目概要占位。
	base := filepath.Base(repoRootAbs)
	return fmt.Sprintf("# 项目概要（用于建立上下文）\n- 项目目录：%s\n- 目标：将用户的 `task_prompt` 和仓库代码/文档过滤后组成可直接粘贴给 AI 的输入文本。\n", base)
}

func buildPromptText(taskPrompt, docsText, overviewText string, files []util.ScannedFile) string {
	var sb strings.Builder

	sb.WriteString("# 你要完成的任务\n")
	sb.WriteString(taskPrompt + "\n")

	sb.WriteString("# 使用约束（过滤/省略规则）\n")
	sb.WriteString(docsText)
	if !strings.Contains(docsText, "@ai.") {
		sb.WriteString("\n\n# 你需要遵循的注释协议（如果仓库中存在标记）\n- 文件级：`@ai.include` / `@ai.exclude` / `@ai.filter: tag`\n- 函数级：`@ai.omit-body` / `@ai.include-body`\n")
	}

	// overviewText already includes a "# 项目概要..." header for minimal structure.
	sb.WriteString("\n")
	sb.WriteString(overviewText)

	sb.WriteString("# 代码（按文件区块组织）\n")

	// Keep stable output order.
	sort.Slice(files, func(i, j int) bool { return files[i].RelPath < files[j].RelPath })

	for i, f := range files {
		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString("## " + f.RelPath + "\n")
		langHint := langHintFromExt(f.RelPath)
		sb.WriteString("```" + langHint + "\n")
		if f.WasTruncated {
			sb.WriteString(fmt.Sprintf("// [已截断] 原始大小=%d bytes，已读取=%d bytes\n", f.Size, int64(len(f.Content))))
		}
		sb.WriteString(f.Content)
		if !strings.HasSuffix(f.Content, "\n") {
			sb.WriteString("\n")
		}
		sb.WriteString("```\n")
	}

	sb.WriteString("\n# 本轮需要你重点回答的问题清单（1-5条）\n")
	sb.WriteString("1. 基于 `task_prompt`，给出建议的解决思路/步骤与关键点。\n")
	sb.WriteString("2. 指出可能的风险/遗漏，并说明需要我方确认的信息。\n")

	return sanitizePrompt(sb.String())
}

func sanitizePrompt(s string) string {
	// Keep it safe for copy/paste: remove trailing nulls and normalize CRLF.
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimRight(s, "\x00")
	// Guard against extremely long repeated whitespace.
	spaceRE := regexp.MustCompile(`\n{3,}`)
	s = spaceRE.ReplaceAllString(s, "\n\n")
	return s
}

func langHintFromExt(relPath string) string {
	ext := strings.ToLower(filepath.Ext(relPath))
	switch ext {
	case ".go":
		return "go"
	case ".ts", ".tsx":
		return "ts"
	case ".js":
		return "js"
	case ".vue":
		return "vue"
	case ".json":
		return "json"
	case ".css":
		return "css"
	case ".html":
		return "html"
	case ".md":
		return "md"
	case ".txt":
		return "text"
	default:
		return "text"
	}
}
