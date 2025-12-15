package handler

import (
	"demo/internal/service"

	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
// 注册所有API路由
//
// 参数:
//   - r: Gin引擎
//   - fileService: 文件服务
func SetupRouter(r *gin.Engine, fileService service.FileService) {
	// 创建文件处理器
	fileHandler := NewFileHandler(fileService)

	// API路由组
	api := r.Group("/api")
	{
		// 文件上传相关路由
		upload := api.Group("/files/upload")
		{
			upload.POST("/init", fileHandler.InitUpload)         // 初始化上传
			upload.POST("/chunk", fileHandler.UploadChunk)       // 上传分块
			upload.POST("/complete", fileHandler.CompleteUpload) // 完成上传
			upload.POST("/abort", fileHandler.AbortUpload)       // 取消上传
		}

		// 文件管理相关路由
		files := api.Group("/files")
		{
			files.GET("", fileHandler.ListFiles)                 // 文件列表
			files.GET("/:id", fileHandler.GetFile)               // 文件详情
			files.GET("/:id/download", fileHandler.DownloadFile) // 下载文件
			files.DELETE("/:id", fileHandler.DeleteFile)         // 删除文件
		}
	}

	// 健康检查路由
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
