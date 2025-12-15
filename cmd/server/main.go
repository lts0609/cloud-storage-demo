package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"demo/internal/config"
	"demo/internal/handler"
	"demo/internal/model"
	"demo/internal/repository"
	"demo/internal/service"
	"demo/internal/storage"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 验证配置
	if err := cfg.Validate(); err != nil {
		log.Fatalf("配置验证失败: %v", err)
	}

	// 初始化数据库
	if err := model.InitDB(cfg); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer model.CloseDB()

	// 初始化对象存储
	minioStorage, err := storage.NewMinIOStorage(&cfg.MinIO)
	if err != nil {
		log.Fatalf("初始化对象存储失败: %v", err)
	}

	// 创建Repository实例
	fileRepo := repository.NewFileRepository(model.DB)
	chunkRepo := repository.NewChunkRepository(model.DB)

	// 创建Service实例
	fileService := service.NewFileService(fileRepo, chunkRepo, minioStorage, cfg)

	// 创建Gin引擎
	r := gin.Default()

	// 设置中间件
	setupMiddleware(r)

	// 设置路由
	handler.SetupRouter(r, fileService)

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	// 启动服务器（在goroutine中）
	go func() {
		log.Printf("服务器启动在端口 %d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("正在关闭服务器...")

	// 优雅关闭，等待最多5秒
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("服务器强制关闭:", err)
	}

	log.Println("服务器已关闭")
}

// setupMiddleware 设置中间件
func setupMiddleware(r *gin.Engine) {
	// 恢复中间件（处理panic）
	r.Use(gin.Recovery())

	// 日志中间件
	r.Use(gin.Logger())

	// CORS中间件（如果需要）
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})
}
