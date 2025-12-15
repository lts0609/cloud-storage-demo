package service

import (
	"context"
	"fmt"
	"io"
	"math"

	"demo/internal/config"
	"demo/internal/model"
	"demo/internal/repository"
	"demo/internal/storage"

	"gorm.io/gorm"
)

// FileService 文件服务接口
// 定义文件相关的业务逻辑操作
type FileService interface {
	// UploadFile 文件上传接口
	// 仅接收一个完整文件的流和元信息，在内部自动完成分块上传流程
	// 适合不需要断点续传、只需“一次性上传完成”的场景
	UploadFile(ctx context.Context, fileName string, fileSize int64, mimeType string, reader io.Reader) (*model.File, error)

	// InitUpload 初始化文件上传
	// 创建文件记录和分块记录，返回上传信息
	InitUpload(ctx context.Context, fileName string, fileSize int64, mimeType string) (*UploadInfo, error)

	// UploadChunk 上传文件分块
	// 将分块数据上传到对象存储，并更新分块记录
	// 使用流式传输，避免将整个分块加载到内存
	UploadChunk(ctx context.Context, fileID string, chunkIndex int, reader io.Reader, size int64) error

	// CompleteUpload 完成文件上传
	// 验证所有分块已上传，更新文件状态为已完成
	CompleteUpload(ctx context.Context, fileID string) error

	// AbortUpload 取消文件上传
	// 删除文件记录、分块记录和对象存储中的分块
	AbortUpload(ctx context.Context, fileID string) error

	// GetFile 获取文件信息
	// 根据文件ID获取文件元数据
	GetFile(ctx context.Context, fileID string) (*model.File, error)

	// ListFiles 获取文件列表
	// 分页查询文件列表
	ListFiles(ctx context.Context, page, pageSize int) (*FileListResult, error)

	// DownloadFile 下载文件
	// 按顺序读取所有分块，返回流式读取器
	DownloadFile(ctx context.Context, fileID string) (io.ReadCloser, int64, string, error)

	// DeleteFile 删除文件
	// 删除文件记录、分块记录和对象存储中的分块
	DeleteFile(ctx context.Context, fileID string) error
}

// UploadInfo 上传信息
// 包含文件ID和分块信息列表
type UploadInfo struct {
	// FileID 文件ID
	FileID string `json:"file_id"`

	// Chunks 分块信息列表
	Chunks []ChunkInfo `json:"chunks"`
}

// ChunkInfo 分块信息
// 包含分块序号和分块大小
type ChunkInfo struct {
	// Index 分块序号（从0开始）
	Index int `json:"index"`

	// Size 分块大小（字节）
	Size int64 `json:"size"`
}

// FileListResult 文件列表结果
// 包含文件列表和分页信息
type FileListResult struct {
	// Files 文件列表
	Files []*model.File `json:"files"`

	// Total 总记录数
	Total int64 `json:"total"`

	// Page 当前页码
	Page int `json:"page"`

	// PageSize 每页大小
	PageSize int `json:"page_size"`

	// TotalPages 总页数
	TotalPages int `json:"total_pages"`
}

// fileService 文件服务实现
type fileService struct {
	// fileRepo 文件仓库
	fileRepo repository.FileRepository

	// chunkRepo 分块仓库
	chunkRepo repository.ChunkRepository

	// storage 对象存储
	storage storage.Storage

	// cfg 配置
	cfg *config.Config
}

// NewFileService 创建文件服务实例
//
// 参数:
//   - fileRepo: 文件仓库
//   - chunkRepo: 分块仓库
//   - storage: 对象存储
//   - cfg: 应用配置
//
// 返回:
//   - FileService: 文件服务接口
func NewFileService(
	fileRepo repository.FileRepository,
	chunkRepo repository.ChunkRepository,
	storage storage.Storage,
	cfg *config.Config,
) FileService {
	return &fileService{
		fileRepo:  fileRepo,
		chunkRepo: chunkRepo,
		storage:   storage,
		cfg:       cfg,
	}
}

// UploadFile 文件上传接口
// 仅接收一个完整文件的流和元信息，在内部自动完成分块上传流程
//
// 参数:
//   - ctx: 上下文对象
//   - fileName: 文件名
//   - fileSize: 文件大小（字节）
//   - mimeType: MIME类型
//   - reader: 文件数据读取器（流式）
//
// 返回:
//   - *model.File: 上传完成后的文件信息
//   - error: 上传失败时返回错误
func (s *fileService) UploadFile(ctx context.Context, fileName string, fileSize int64, mimeType string, reader io.Reader) (*model.File, error) {
	// 1. 基本校验
	if fileSize <= 0 {
		return nil, fmt.Errorf("文件大小必须大于0")
	}
	if fileSize > s.cfg.Upload.MaxFileSize {
		return nil, fmt.Errorf("文件大小超过限制: %d > %d", fileSize, s.cfg.Upload.MaxFileSize)
	}

	// 2. 计算分块数量
	chunkSize := s.cfg.Upload.ChunkSize
	chunkCount := int(math.Ceil(float64(fileSize) / float64(chunkSize)))

	// 3. 在事务中创建文件记录和所有分块元数据
	var file *model.File
	err := s.fileRepo.WithTransaction(ctx, func(tx *gorm.DB) error {
		// 创建文件记录，初始状态为 uploading
		file = &model.File{
			Name:       fileName,
			Size:       fileSize,
			MimeType:   mimeType,
			ChunkCount: chunkCount,
			Status:     model.FileStatusUploading,
		}

		if err := tx.Create(file).Error; err != nil {
			return fmt.Errorf("创建文件记录失败: %w", err)
		}

		// 创建分块记录
		for i := 0; i < chunkCount; i++ {
			// 计算当前分块的大小（最后一个分块可能小于chunkSize）
			currentChunkSize := chunkSize
			if i == chunkCount-1 {
				currentChunkSize = fileSize - int64(i)*chunkSize
			}

			// 生成对象键
			objectKey := fmt.Sprintf("chunks/%s/%d", file.ID, i)

			chunk := &model.Chunk{
				FileID:    file.ID,
				Index:     i,
				Size:      currentChunkSize,
				ObjectKey: objectKey,
				Status:    model.ChunkStatusPending,
			}

			if err := tx.Create(chunk).Error; err != nil {
				return fmt.Errorf("创建分块记录失败: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// 4. 顺序读取输入流并上传每个分块
	// 为了保证和元数据一致，这里再次从数据库中按顺序取出所有分块
	chunks, err := s.chunkRepo.GetByFileID(ctx, file.ID)
	if err != nil {
		return nil, fmt.Errorf("获取分块列表失败: %w", err)
	}

	// 防御性校验
	if len(chunks) != chunkCount {
		return nil, fmt.Errorf("分块数量不匹配: 期望 %d, 实际 %d", chunkCount, len(chunks))
	}

	for _, chunk := range chunks {
		// 使用 LimitReader 保证每次只从总流中读取当前分块大小的数据
		limitedReader := io.LimitReader(reader, chunk.Size)

		// 将当前分块流式写入对象存储
		if err := s.storage.PutObject(ctx, chunk.ObjectKey, limitedReader, chunk.Size, file.MimeType); err != nil {
			return nil, fmt.Errorf("上传分块到对象存储失败 [index=%d]: %w", chunk.Index, err)
		}

		// 上传成功后标记该分块为 uploaded
		chunk.Status = model.ChunkStatusUploaded
		if err := s.chunkRepo.Update(ctx, chunk); err != nil {
			return nil, fmt.Errorf("更新分块状态失败 [index=%d]: %w", chunk.Index, err)
		}
	}

	// 5. 校验所有分块状态并标记文件为 completed
	// 重新读取以确保状态一致（也可复用上面的切片，这里更偏保守一些）
	chunks, err = s.chunkRepo.GetByFileID(ctx, file.ID)
	if err != nil {
		return nil, fmt.Errorf("获取分块列表失败: %w", err)
	}
	if len(chunks) != file.ChunkCount {
		return nil, fmt.Errorf("分块数量不匹配: 期望 %d, 实际 %d", file.ChunkCount, len(chunks))
	}

	for _, chunk := range chunks {
		if !chunk.IsUploaded() {
			return nil, fmt.Errorf("分块 %d 未上传完成", chunk.Index)
		}
	}

	// 可选：抽样验证对象存储中的数据是否存在（首尾分块）
	if len(chunks) > 0 {
		first := chunks[0]
		exists, err := s.storage.ObjectExists(ctx, first.ObjectKey)
		if err != nil {
			return nil, fmt.Errorf("验证分块失败: %w", err)
		}
		if !exists {
			return nil, fmt.Errorf("分块不存在: %s", first.ObjectKey)
		}

		if len(chunks) > 1 {
			last := chunks[len(chunks)-1]
			exists, err = s.storage.ObjectExists(ctx, last.ObjectKey)
			if err != nil {
				return nil, fmt.Errorf("验证分块失败: %w", err)
			}
			if !exists {
				return nil, fmt.Errorf("分块不存在: %s", last.ObjectKey)
			}
		}
	}

	// 6. 更新文件状态为 completed
	file.Status = model.FileStatusCompleted
	if err := s.fileRepo.Update(ctx, file); err != nil {
		return nil, fmt.Errorf("更新文件状态失败: %w", err)
	}

	return file, nil
}

// InitUpload 初始化文件上传
// 创建文件记录和分块记录，返回上传信息
//
// 参数:
//   - ctx: 上下文对象
//   - fileName: 文件名
//   - fileSize: 文件大小（字节）
//   - mimeType: MIME类型
//
// 返回:
//   - *UploadInfo: 上传信息
//   - error: 初始化失败时返回错误
func (s *fileService) InitUpload(ctx context.Context, fileName string, fileSize int64, mimeType string) (*UploadInfo, error) {
	// 验证文件大小
	if fileSize <= 0 {
		return nil, fmt.Errorf("文件大小必须大于0")
	}

	if fileSize > s.cfg.Upload.MaxFileSize {
		return nil, fmt.Errorf("文件大小超过限制: %d > %d", fileSize, s.cfg.Upload.MaxFileSize)
	}

	// 计算分块数量
	chunkSize := s.cfg.Upload.ChunkSize
	chunkCount := int(math.Ceil(float64(fileSize) / float64(chunkSize)))

	// 使用事务创建文件记录和分块记录，确保数据一致性
	var file *model.File
	chunks := make([]*model.Chunk, 0, chunkCount)
	chunkInfos := make([]ChunkInfo, 0, chunkCount)

	// 在事务中创建文件记录和分块记录
	err := s.fileRepo.WithTransaction(ctx, func(tx *gorm.DB) error {
		// 创建文件记录
		file = &model.File{
			Name:       fileName,
			Size:       fileSize,
			MimeType:   mimeType,
			ChunkCount: chunkCount,
			Status:     model.FileStatusUploading,
		}

		if err := tx.Create(file).Error; err != nil {
			return fmt.Errorf("创建文件记录失败: %w", err)
		}

		// 创建分块记录
		for i := 0; i < chunkCount; i++ {
			// 计算当前分块的大小（最后一个分块可能小于chunkSize）
			currentChunkSize := chunkSize
			if i == chunkCount-1 {
				// 最后一个分块
				currentChunkSize = fileSize - int64(i)*chunkSize
			}

			// 生成对象键
			objectKey := fmt.Sprintf("chunks/%s/%d", file.ID, i)

			chunk := &model.Chunk{
				FileID:    file.ID,
				Index:     i,
				Size:      currentChunkSize,
				ObjectKey: objectKey,
				Status:    model.ChunkStatusPending,
			}

			if err := tx.Create(chunk).Error; err != nil {
				return fmt.Errorf("创建分块记录失败: %w", err)
			}

			chunks = append(chunks, chunk)
			chunkInfos = append(chunkInfos, ChunkInfo{
				Index: i,
				Size:  currentChunkSize,
			})
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &UploadInfo{
		FileID: file.ID,
		Chunks: chunkInfos,
	}, nil
}

// UploadChunk 上传文件分块
// 将分块数据上传到对象存储，并更新分块记录
// 使用流式传输，避免将整个分块加载到内存
//
// 参数:
//   - ctx: 上下文对象
//   - fileID: 文件ID
//   - chunkIndex: 分块序号
//   - reader: 分块数据读取器（流式）
//   - size: 分块大小
//
// 返回:
//   - error: 上传失败时返回错误
func (s *fileService) UploadChunk(ctx context.Context, fileID string, chunkIndex int, reader io.Reader, size int64) error {
	// 获取文件信息
	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 验证文件状态
	if !file.IsUploading() {
		return fmt.Errorf("文件状态不允许上传: %s", file.Status)
	}

	// 获取分块信息
	chunk, err := s.chunkRepo.GetByFileIDAndIndex(ctx, fileID, chunkIndex)
	if err != nil {
		return fmt.Errorf("获取分块信息失败: %w", err)
	}

	// 验证分块大小
	if size != chunk.Size {
		return fmt.Errorf("分块大小不匹配: 期望 %d, 实际 %d", chunk.Size, size)
	}

	// 幂等性检查：如果分块已上传，验证对象存储中是否存在
	if chunk.IsUploaded() {
		exists, err := s.storage.ObjectExists(ctx, chunk.ObjectKey)
		if err != nil {
			return fmt.Errorf("检查分块是否存在失败: %w", err)
		}
		if exists {
			// 分块已上传，直接返回
			return nil
		}
		// 如果数据库标记为已上传但对象存储中不存在，重新上传
	}

	// 流式上传分块到对象存储
	if err := s.storage.PutObject(ctx, chunk.ObjectKey, reader, chunk.Size, file.MimeType); err != nil {
		return fmt.Errorf("上传分块到对象存储失败: %w", err)
	}

	// 更新分块状态为已上传
	chunk.Status = model.ChunkStatusUploaded
	if err := s.chunkRepo.Update(ctx, chunk); err != nil {
		return fmt.Errorf("更新分块状态失败: %w", err)
	}

	return nil
}

// CompleteUpload 完成文件上传
// 验证所有分块已上传，更新文件状态为已完成
// 优化：使用数据库状态检查，而不是逐个查询对象存储
//
// 参数:
//   - ctx: 上下文对象
//   - fileID: 文件ID
//
// 返回:
//   - error: 完成失败时返回错误
func (s *fileService) CompleteUpload(ctx context.Context, fileID string) error {
	// 获取文件信息
	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 验证文件状态
	if !file.IsUploading() {
		return fmt.Errorf("文件状态不允许完成上传: %s", file.Status)
	}

	// 获取所有分块
	chunks, err := s.chunkRepo.GetByFileID(ctx, fileID)
	if err != nil {
		return fmt.Errorf("获取分块列表失败: %w", err)
	}

	// 验证分块数量
	if len(chunks) != file.ChunkCount {
		return fmt.Errorf("分块数量不匹配: 期望 %d, 实际 %d", file.ChunkCount, len(chunks))
	}

	// 使用数据库状态检查所有分块是否已上传（性能优化）
	// 不再逐个查询对象存储，而是检查数据库中的状态
	for _, chunk := range chunks {
		if !chunk.IsUploaded() {
			return fmt.Errorf("分块 %d 未上传", chunk.Index)
		}
	}

	// 可选：抽样验证对象存储（只验证部分分块，进一步提高性能）
	// 对于大文件，可以只验证第一个和最后一个分块
	if len(chunks) > 0 {
		// 验证第一个分块
		exists, err := s.storage.ObjectExists(ctx, chunks[0].ObjectKey)
		if err != nil {
			return fmt.Errorf("验证分块失败: %w", err)
		}
		if !exists {
			return fmt.Errorf("分块不存在: %s", chunks[0].ObjectKey)
		}

		// 验证最后一个分块
		if len(chunks) > 1 {
			lastChunk := chunks[len(chunks)-1]
			exists, err := s.storage.ObjectExists(ctx, lastChunk.ObjectKey)
			if err != nil {
				return fmt.Errorf("验证分块失败: %w", err)
			}
			if !exists {
				return fmt.Errorf("分块不存在: %s", lastChunk.ObjectKey)
			}
		}
	}

	// 更新文件状态为已完成
	file.Status = model.FileStatusCompleted
	if err := s.fileRepo.Update(ctx, file); err != nil {
		return fmt.Errorf("更新文件状态失败: %w", err)
	}

	return nil
}

// AbortUpload 取消文件上传
// 删除文件记录、分块记录和对象存储中的分块
//
// 参数:
//   - ctx: 上下文对象
//   - fileID: 文件ID
//
// 返回:
//   - error: 取消失败时返回错误
func (s *fileService) AbortUpload(ctx context.Context, fileID string) error {
	// 获取所有分块
	chunks, err := s.chunkRepo.GetByFileID(ctx, fileID)
	if err != nil {
		return fmt.Errorf("获取分块列表失败: %w", err)
	}

	// 删除对象存储中的分块
	if len(chunks) > 0 {
		objectKeys := make([]string, 0, len(chunks))
		for _, chunk := range chunks {
			objectKeys = append(objectKeys, chunk.ObjectKey)
		}
		// 尝试删除对象存储，但不阻塞数据库清理
		_ = s.storage.DeleteObjects(ctx, objectKeys)
	}

	// 硬删除分块记录
	if err := s.chunkRepo.HardDeleteByFileID(ctx, fileID); err != nil {
		return fmt.Errorf("删除分块记录失败: %w", err)
	}

	// 硬删除文件记录
	if err := s.fileRepo.HardDelete(ctx, fileID); err != nil {
		return fmt.Errorf("删除文件记录失败: %w", err)
	}

	return nil
}

// GetFile 获取文件信息
// 根据文件ID获取文件元数据
//
// 参数:
//   - ctx: 上下文对象
//   - fileID: 文件ID
//
// 返回:
//   - *model.File: 文件信息
//   - error: 获取失败时返回错误
func (s *fileService) GetFile(ctx context.Context, fileID string) (*model.File, error) {
	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		return nil, fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 如果文件已删除，返回错误
	if file.IsDeleted() {
		return nil, fmt.Errorf("文件已删除")
	}

	return file, nil
}

// ListFiles 获取文件列表
// 分页查询文件列表
//
// 参数:
//   - ctx: 上下文对象
//   - page: 页码（从1开始）
//   - pageSize: 每页大小
//
// 返回:
//   - *FileListResult: 文件列表结果
//   - error: 查询失败时返回错误
func (s *fileService) ListFiles(ctx context.Context, page, pageSize int) (*FileListResult, error) {
	// 验证参数
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 查询文件列表
	files, total, err := s.fileRepo.List(ctx, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("查询文件列表失败: %w", err)
	}

	// 计算总页数
	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

	return &FileListResult{
		Files:      files,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// DownloadFile 下载文件
// 按顺序读取所有分块，返回流式读取器
//
// 参数:
//   - ctx: 上下文对象
//   - fileID: 文件ID
//
// 返回:
//   - io.ReadCloser: 文件数据读取器
//   - int64: 文件大小
//   - string: MIME类型
//   - error: 下载失败时返回错误
func (s *fileService) DownloadFile(ctx context.Context, fileID string) (io.ReadCloser, int64, string, error) {
	// 获取文件信息（包含所有分块）
	file, err := s.fileRepo.GetByIDWithChunks(ctx, fileID)
	if err != nil {
		return nil, 0, "", fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 验证文件状态
	if !file.IsCompleted() {
		return nil, 0, "", fmt.Errorf("文件未完成上传，无法下载")
	}

	// 验证分块数量
	if len(file.Chunks) != file.ChunkCount {
		return nil, 0, "", fmt.Errorf("分块数量不匹配: 期望 %d, 实际 %d", file.ChunkCount, len(file.Chunks))
	}

	// 创建管道用于流式读取
	pr, pw := io.Pipe()

	// 启动goroutine按顺序读取分块
	go func() {
		defer pw.Close()

		for _, chunk := range file.Chunks {
			// 从对象存储读取分块
			chunkReader, err := s.storage.GetObject(ctx, chunk.ObjectKey)
			if err != nil {
				pw.CloseWithError(fmt.Errorf("读取分块失败 [%s]: %w", chunk.ObjectKey, err))
				return
			}

			// 将分块数据写入管道
			if _, err := io.Copy(pw, chunkReader); err != nil {
				chunkReader.Close()
				pw.CloseWithError(fmt.Errorf("复制分块数据失败: %w", err))
				return
			}

			// 关闭分块读取器
			chunkReader.Close()
		}
	}()

	return pr, file.Size, file.MimeType, nil
}

// DeleteFile 删除文件
// 删除文件记录、分块记录和对象存储中的分块
//
// 参数:
//   - ctx: 上下文对象
//   - fileID: 文件ID
//
// 返回:
//   - error: 删除失败时返回错误
func (s *fileService) DeleteFile(ctx context.Context, fileID string) error {
	// 获取文件信息（包含所有分块）
	file, err := s.fileRepo.GetByIDWithChunks(ctx, fileID)
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 先删除对象存储中的分块，成功后再删除数据库记录（保证数据一致性）
	if len(file.Chunks) > 0 {
		objectKeys := make([]string, 0, len(file.Chunks))
		for _, chunk := range file.Chunks {
			objectKeys = append(objectKeys, chunk.ObjectKey)
		}

		// 使用批量删除，提高性能
		if err := s.storage.DeleteObjects(ctx, objectKeys); err != nil {
			// 如果对象存储删除失败，不删除数据库记录，保证数据一致性
			return fmt.Errorf("删除对象存储失败: %w", err)
		}
	}

	// 只有对象存储删除成功后才删除数据库记录
	// 硬删除分块记录
	if err := s.chunkRepo.HardDeleteByFileID(ctx, fileID); err != nil {
		return fmt.Errorf("删除分块记录失败: %w", err)
	}

	// 硬删除文件记录
	if err := s.fileRepo.HardDelete(ctx, fileID); err != nil {
		return fmt.Errorf("删除文件记录失败: %w", err)
	}

	return nil
}
