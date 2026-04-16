package main

import (
	"context"
	"log"
	"service/config"
	"service/controller"
	"service/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if !cfg.EnableListen {
		resp, err := services.GeneratePrompt(context.Background(), services.GeneratePromptRequest{}, cfg)
		if err != nil {
			log.Fatalf("生成提示词文件失败: %v", err)
		}
		log.Printf("已生成提示词文件: %s", resp.OutputPath)
		return
	}

	r := gin.Default()
	controller.RegisterRoutes(r, cfg)

	// Gin 默认会在控制台输出访问日志。
	if err := r.Run(cfg.ListenAddr); err != nil {
		log.Fatalf("启动 HTTP 服务失败: %v", err)
	}
}
