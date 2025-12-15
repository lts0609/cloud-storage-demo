package handler

import (
	"net/http"
	"strconv"

	"demo/internal/service"

	"github.com/gin-gonic/gin"
)

// FileHandler 文件处理器
// 处理文件相关的HTTP请求
type FileHandler struct {
	// fileService 文件服务
	fileService service.FileService
}

// NewFileHandler 创建文件处理器实例
//
// 参数:
//   - fileService: 文件服务
//
// 返回:
//   - *FileHandler: 文件处理器
func NewFileHandler(fileService service.FileService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
	}
}

// UploadFile 文件上传接口
// POST /api/files/upload
//
// 请求:
//
//	Content-Type: multipart/form-data
//	file: [binary data]
//
// 响应:
//
//	{
//	  "code": 0,
//	  "message": "success",
//	  "data": {
//	    "id": "uuid",
//	    "name": "example.txt",
//	    "size": 10485760,
//	    "mime_type": "text/plain",
//	    "chunk_count": 1,
//	    "status": "completed",
//	    ...
//	  }
//	}
//
// 该接口对客户端只暴露一个文件上传入口，内部会自动完成初始化、分块上传和完成上传等流程。
func (h *FileHandler) UploadFile(c *gin.Context) {
	// 从multipart表单中获取文件
	fileHeader, err := c.FormFile("file")
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "文件不能为空: "+err.Error())
		return
	}

	// 打开文件（流式传输）
	src, err := fileHeader.Open()
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "READ_FILE_FAILED", err.Error())
		return
	}
	defer src.Close()

	// 从请求头中获取MIME类型（如果有），否则留空由服务层处理/存储
	mimeType := fileHeader.Header.Get("Content-Type")

	// 调用服务层的上传接口，在内部完成分块和合并逻辑
	file, err := h.fileService.UploadFile(
		c.Request.Context(),
		fileHeader.Filename,
		fileHeader.Size,
		mimeType,
		src,
	)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "UPLOAD_FILE_FAILED", err.Error())
		return
	}

	SuccessResponse(c, file)
}

// GetFile 获取文件详情
// GET /api/files/:id
//
// 响应:
//
//	{
//	  "code": 0,
//	  "message": "success",
//	  "data": {
//	    "id": "uuid",
//	    "name": "example.txt",
//	    "size": 10485760,
//	    "mime_type": "text/plain",
//	    "chunk_count": 1,
//	    "status": "completed",
//	    "created_at": "2024-01-01T00:00:00Z",
//	    "updated_at": "2024-01-01T00:00:00Z"
//	  }
//	}
func (h *FileHandler) GetFile(c *gin.Context) {
	fileID := c.Param("id")
	if fileID == "" {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "文件ID不能为空")
		return
	}

	file, err := h.fileService.GetFile(c.Request.Context(), fileID)
	if err != nil {
		ErrorResponse(c, http.StatusNotFound, "FILE_NOT_FOUND", err.Error())
		return
	}

	SuccessResponse(c, file)
}

// ListFiles 获取文件列表
// GET /api/files?page=1&page_size=20
//
// 查询参数:
//   - page: 页码（默认1）
//   - page_size: 每页大小（默认20，最大100）
//
// 响应:
//
//	{
//	  "code": 0,
//	  "message": "success",
//	  "data": {
//	    "files": [...],
//	    "total": 100,
//	    "page": 1,
//	    "page_size": 20,
//	    "total_pages": 5
//	  }
//	}
func (h *FileHandler) ListFiles(c *gin.Context) {
	// 获取查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	result, err := h.fileService.ListFiles(c.Request.Context(), page, pageSize)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "LIST_FILES_FAILED", err.Error())
		return
	}

	SuccessResponse(c, result)
}

// DownloadFile 下载文件
// GET /api/files/:id/download
//
// 响应:
//
//	Content-Type: [文件MIME类型]
//	Content-Length: [文件大小]
//	[文件数据流]
func (h *FileHandler) DownloadFile(c *gin.Context) {
	fileID := c.Param("id")
	if fileID == "" {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "文件ID不能为空")
		return
	}

	// 获取文件流
	reader, size, mimeType, err := h.fileService.DownloadFile(c.Request.Context(), fileID)
	if err != nil {
		ErrorResponse(c, http.StatusNotFound, "FILE_NOT_FOUND", err.Error())
		return
	}
	defer reader.Close()

	// 设置响应头
	c.Header("Content-Type", mimeType)
	c.Header("Content-Length", strconv.FormatInt(size, 10))
	c.Header("Content-Disposition", "attachment")

	// 流式返回文件数据
	c.DataFromReader(http.StatusOK, size, mimeType, reader, nil)
}

// DeleteFile 删除文件
// DELETE /api/files/:id
//
// 响应:
//
//	{
//	  "code": 0,
//	  "message": "success"
//	}
func (h *FileHandler) DeleteFile(c *gin.Context) {
	fileID := c.Param("id")
	if fileID == "" {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "文件ID不能为空")
		return
	}

	if err := h.fileService.DeleteFile(c.Request.Context(), fileID); err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "DELETE_FILE_FAILED", err.Error())
		return
	}

	SuccessResponse(c, nil)
}
