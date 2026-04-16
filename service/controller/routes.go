package controller

import (
	"service/config"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, cfg config.Config) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	// generate ask_ai_xxx.txt content from repo_root + task_prompt
	r.POST("/api/prompt/generate", func(c *gin.Context) {
		// Controller is intentionally thin: delegate actual generation to the service layer.
		var req GeneratePromptRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"ok": false, "error": err.Error()})
			return
		}

		resp, err := GeneratePrompt(c.Request.Context(), req, cfg)
		if err != nil {
			c.JSON(500, gin.H{"ok": false, "error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"ok": true, "data": resp})
	})
}
