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

// InitUploadRequest 初始化上传请求
type InitUploadRequest struct {
	// FileName 文件名
	FileName string `json:"file_name" binding:"required"`

	// FileSize 文件大小（字节）
	FileSize int64 `json:"file_size" binding:"required,min=1"`

	// MimeType MIME类型（可选）
	MimeType string `json:"mime_type"`
}

// InitUpload 初始化文件上传
// POST /api/files/upload/init
//
// 请求体:
//
//	{
//	  "file_name": "example.txt",
//	  "file_size": 10485760,
//	  "mime_type": "text/plain"
//	}
//
// 响应:
//
//	{
//	  "code": 0,
//	  "message": "success",
//	  "data": {
//	    "file_id": "uuid",
//	    "chunks": [
//	      {"index": 0, "size": 10485760}
//	    ]
//	  }
//	}
func (h *FileHandler) InitUpload(c *gin.Context) {
	var req InitUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	uploadInfo, err := h.fileService.InitUpload(c.Request.Context(), req.FileName, req.FileSize, req.MimeType)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INIT_UPLOAD_FAILED", err.Error())
		return
	}

	SuccessResponse(c, uploadInfo)
}

// UploadChunk 上传文件分块
// POST /api/files/upload/chunk
//
// 请求:
//
//	Content-Type: multipart/form-data
//	file_id: uuid
//	chunk_index: 0
//	chunk: [binary data]
//
// 响应:
//
//	{
//	  "code": 0,
//	  "message": "success"
//	}
func (h *FileHandler) UploadChunk(c *gin.Context) {
	// 获取表单参数
	fileID := c.PostForm("file_id")
	if fileID == "" {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "file_id不能为空")
		return
	}

	chunkIndexStr := c.PostForm("chunk_index")
	chunkIndex, err := strconv.Atoi(chunkIndexStr)
	if err != nil || chunkIndex < 0 {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "chunk_index无效")
		return
	}

	// 从multipart form获取文件
	file, err := c.FormFile("chunk")
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "分块数据不能为空: "+err.Error())
		return
	}

	// 打开文件（流式传输，不读取到内存）
	src, err := file.Open()
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "READ_CHUNK_FAILED", err.Error())
		return
	}
	defer src.Close()

	// 流式上传分块（不读取到内存，直接传递reader）
	if err := h.fileService.UploadChunk(c.Request.Context(), fileID, chunkIndex, src, file.Size); err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "UPLOAD_CHUNK_FAILED", err.Error())
		return
	}

	SuccessResponse(c, nil)
}

// CompleteUploadRequest 完成上传请求
type CompleteUploadRequest struct {
	// FileID 文件ID
	FileID string `json:"file_id" binding:"required"`
}

// CompleteUpload 完成文件上传
// POST /api/files/upload/complete
//
// 请求体:
//
//	{
//	  "file_id": "uuid"
//	}
//
// 响应:
//
//	{
//	  "code": 0,
//	  "message": "success"
//	}
func (h *FileHandler) CompleteUpload(c *gin.Context) {
	var req CompleteUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	if err := h.fileService.CompleteUpload(c.Request.Context(), req.FileID); err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "COMPLETE_UPLOAD_FAILED", err.Error())
		return
	}

	SuccessResponse(c, nil)
}

// AbortUploadRequest 取消上传请求
type AbortUploadRequest struct {
	// FileID 文件ID
	FileID string `json:"file_id" binding:"required"`
}

// AbortUpload 取消文件上传
// POST /api/files/upload/abort
//
// 请求体:
//
//	{
//	  "file_id": "uuid"
//	}
//
// 响应:
//
//	{
//	  "code": 0,
//	  "message": "success"
//	}
func (h *FileHandler) AbortUpload(c *gin.Context) {
	var req AbortUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	if err := h.fileService.AbortUpload(c.Request.Context(), req.FileID); err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "ABORT_UPLOAD_FAILED", err.Error())
		return
	}

	SuccessResponse(c, nil)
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
