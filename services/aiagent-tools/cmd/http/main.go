package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"github.com/flydf2/edu-plat/services/aiagent-tools/internal/config"
	"github.com/flydf2/edu-plat/services/aiagent-tools/internal/handler"
	"github.com/flydf2/edu-plat/services/aiagent-tools/internal/middleware"
	"github.com/flydf2/edu-plat/services/aiagent-tools/pkg/logger"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	logger.Init()

	// 创建路由
	r := http.NewServeMux()

	// 注册路由
	handler.RegisterRoutes(r)

	// 添加中间件
	handled := middleware.ApplyMiddleware(r)

	// 启动服务器
	port := os.Getenv("PORT")
	if port == "" {
		port = cfg.Server.Port
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Server starting on %s", addr)

	if err := http.ListenAndServe(addr, handled); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
