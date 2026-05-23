package main

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"weibo/config"
	"weibo/database"
	"weibo/pkg/logger"
	"weibo/routes"
	"weibo/services"
	"weibo/utils"
)

func main() {
	// 初始化日志
	logger.Init()

	// 加载配置
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		slog.Error("failed to load config", "error", err)
		return
	}

	// 初始化数据库连接
	err = database.InitDB(cfg)
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		return
	}

	// 自动迁移表结构
	err = database.AutoMigrateTables()
	if err != nil {
		slog.Error("failed to migrate tables", "error", err)
		return
	}

	// 初始化JWT工具
	jwtUtil := utils.NewJWTUtil(cfg.JWTSecret)

	// 初始化服务
	userService := services.NewUserService(jwtUtil)
	postService := services.NewPostService()
	commentService := services.NewCommentService()

	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	// 创建Gin引擎
	r := gin.Default()

	// 设置路由
	routes.SetupRoutes(r, userService, postService, commentService, jwtUtil)

	slog.Info("weibo application started", "port", "8080")

	// 启动服务器
	if err := r.Run(":8080"); err != nil {
		slog.Error("failed to start server", "error", err)
	}
}