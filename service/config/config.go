package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	// EnableListen 为 true 时启动 HTTP 服务并等待请求；
	// 为 false 时，程序启动后会直接按配置生成一次 txt 并结束。
	EnableListen bool `json:"enable_listen"`

	ListenAddr string `json:"listen_addr"`

	// RepoRoot 是要扫描的仓库根目录。
	// 当接口未传 repo_root 时，会回退到这里的配置值。
	RepoRoot string `json:"repo_root"`

	// TaskPrompt 是要写入生成结果中的任务描述。
	// 当接口未传 task_prompt 时，会回退到这里的配置值。
	TaskPrompt string `json:"task_prompt"`

	// OutputDirName 会在 repo_root 下创建，对应生成 ask_ai_*.txt 的默认输出目录名。
	OutputDirName string `json:"output_dir_name"`
	MaxFileBytes  int64  `json:"max_file_bytes"`

	IncludeExtensions []string `json:"include_extensions"`
	ExcludeDirs       []string `json:"exclude_dirs"`
	ExcludeFiles      []string `json:"exclude_files"`

	// GlobalStrip 用于对“全局支持块过滤的文件类型”进行过滤。
	// 当前主要用于 .html（例如过滤 style/script 块）。
	GlobalStrip []string `json:"global_strip"`

	// VueStrip 仅作用于 .vue 文件，并且优先级高于 GlobalStrip。
	// 规则：如果 VueStrip 为空，则 .vue 文件不做任何块过滤（即使 GlobalStrip 非空）。
	// 可选值：style、script、template
	VueStrip []string `json:"vue_strip"`

	// DocFiles 会从 <repo_root>/docs/ 目录中读取，并追加到「使用约束」区域。
	DocFiles []string `json:"doc_files"`
}

// Load 会在每次启动时按顺序读取配置。
// 打包运行时优先读取“exe 同级”的配置；
// 开发时执行 go run . 则会额外读取“当前工作目录”的配置。
func Load() Config {
	cfg := Config{}

	exe, err := os.Executable()
	if err == nil {
		baseDir := filepath.Dir(exe)
		loadJSON(filepath.Join(baseDir, "config", "config_default.json"), &cfg)
		loadJSON(filepath.Join(baseDir, "config.json"), &cfg)
	}

	if wd, err := os.Getwd(); err == nil {
		loadJSON(filepath.Join(wd, "config", "config_default.json"), &cfg)
		loadJSON(filepath.Join(wd, "config.json"), &cfg)
	}

	return cfg
}

func loadJSON(path string, cfg *Config) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}

	// 尽力覆盖已有配置；解析失败时忽略该文件。
	_ = json.Unmarshal(b, cfg)
}
