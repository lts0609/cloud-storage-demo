package benchmark

import (
	"bytes"
	"context"
	"testing"

	"demo/internal/config"
	"demo/internal/model"
	"demo/internal/repository"
	"demo/internal/service"
)

// BenchmarkFileService_InitUpload 测试初始化上传性能
func BenchmarkFileService_InitUpload(b *testing.B) {
	db := setupBenchmarkDB(b)
	fileRepo := repository.NewFileRepository(db)
	chunkRepo := repository.NewChunkRepository(db)
	mockStorage := &mockStorage{}

	cfg := &config.Config{
		Upload: config.UploadConfig{
			ChunkSize:   10 * 1024 * 1024,         // 10MB
			MaxFileSize: 100 * 1024 * 1024 * 1024, // 100GB
		},
	}

	fileService := service.NewFileService(fileRepo, chunkRepo, mockStorage, cfg)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := fileService.InitUpload(context.Background(), "test.txt", 100*1024*1024, "text/plain")
		if err != nil {
			b.Fatalf("初始化上传失败: %v", err)
		}
	}
}

// BenchmarkFileService_UploadChunk 测试上传分块性能
func BenchmarkFileService_UploadChunk(b *testing.B) {
	db := setupBenchmarkDB(b)
	fileRepo := repository.NewFileRepository(db)
	chunkRepo := repository.NewChunkRepository(db)
	mockStorage := &mockStorage{}

	cfg := &config.Config{
		Upload: config.UploadConfig{
			ChunkSize:   10 * 1024 * 1024,         // 10MB
			MaxFileSize: 100 * 1024 * 1024 * 1024, // 100GB
		},
	}

	fileService := service.NewFileService(fileRepo, chunkRepo, mockStorage, cfg)

	// 初始化上传
	uploadInfo, err := fileService.InitUpload(context.Background(), "test.txt", 100*1024*1024, "text/plain")
	if err != nil {
		b.Fatalf("初始化上传失败: %v", err)
	}

	// 准备测试数据（10MB）
	chunkData := make([]byte, 10*1024*1024)
	reader := bytes.NewReader(chunkData)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 重置reader位置
		reader.Seek(0, 0)
		err := fileService.UploadChunk(context.Background(), uploadInfo.FileID, 0, reader, int64(len(chunkData)))
		if err != nil {
			b.Fatalf("上传分块失败: %v", err)
		}
	}
}

// BenchmarkFileService_ListFiles 测试文件列表查询性能
func BenchmarkFileService_ListFiles(b *testing.B) {
	db := setupBenchmarkDB(b)
	fileRepo := repository.NewFileRepository(db)
	chunkRepo := repository.NewChunkRepository(db)
	mockStorage := &mockStorage{}

	cfg := &config.Config{
		Upload: config.UploadConfig{
			ChunkSize:   10 * 1024 * 1024,
			MaxFileSize: 100 * 1024 * 1024 * 1024,
		},
	}

	fileService := service.NewFileService(fileRepo, chunkRepo, mockStorage, cfg)

	// 创建测试数据
	ctx := context.Background()
	for i := 0; i < 100; i++ {
		file := &model.File{
			Name:       "test.txt",
			Size:       1024,
			MimeType:   "text/plain",
			ChunkCount: 1,
			Status:     model.FileStatusCompleted,
		}
		if err := fileRepo.Create(ctx, file); err != nil {
			b.Fatalf("创建文件失败: %v", err)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := fileService.ListFiles(context.Background(), 1, 20)
		if err != nil {
			b.Fatalf("获取文件列表失败: %v", err)
		}
	}
}
