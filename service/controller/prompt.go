package controller

import (
	"context"

	"service/config"
	"service/services"
)

// GeneratePromptRequest is the JSON body sent from the browser plugin.
type GeneratePromptRequest struct {
	RepoRoot string `json:"repo_root"` // absolute or relative path to the repo root

	TaskPrompt string `json:"task_prompt"`

	MaxFileBytes int64    `json:"max_file_bytes,omitempty"`
	OutputDir    string   `json:"output_dir,omitempty"` // optional override: absolute or relative to repo_root
	Extensions   []string `json:"include_extensions,omitempty"`
}

type GeneratePromptResponse = services.GeneratePromptResponse

func GeneratePrompt(ctx context.Context, req GeneratePromptRequest, cfg config.Config) (GeneratePromptResponse, error) {
	greq := services.GeneratePromptRequest{
		RepoRoot:     req.RepoRoot,
		TaskPrompt:   req.TaskPrompt,
		MaxFileBytes: req.MaxFileBytes,
		OutputDir:    req.OutputDir,
		Extensions:   req.Extensions,
	}
	return services.GeneratePrompt(ctx, greq, cfg)
}
