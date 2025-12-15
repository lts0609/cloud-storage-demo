package benchmark

import (
	"context"
	"fmt"
	"io"
	"testing"

	"demo/internal/config"
	"demo/internal/model"
	"demo/internal/repository"
	"demo/internal/service"
)

// BenchmarkFileService_DownloadFile_Small 测试下载小文件性能（< 10MB）
func BenchmarkFileService_DownloadFile_Small(b *testing.B) {
	db := setupBenchmarkDB(b)
	fileRepo := repository.NewFileRepository(db)
	chunkRepo := repository.NewChunkRepository(db)

	// 准备测试数据（5MB）
	testData := make([]byte, 5*1024*1024)
	mockStorage := &mockStorageWithData{data: testData}

	cfg := &config.Config{
		Upload: config.UploadConfig{
			ChunkSize:   10 * 1024 * 1024,
			MaxFileSize: 100 * 1024 * 1024 * 1024,
		},
	}

	fileService := service.NewFileService(fileRepo, chunkRepo, mockStorage, cfg)

	// 创建测试文件
	ctx := context.Background()
	file := &model.File{
		Name:       "test.txt",
		Size:       int64(len(testData)),
		MimeType:   "text/plain",
		ChunkCount: 1,
		Status:     model.FileStatusCompleted,
	}
	if err := fileRepo.Create(ctx, file); err != nil {
		b.Fatalf("创建文件失败: %v", err)
	}

	// 创建分块记录
	chunk := &model.Chunk{
		FileID:    file.ID,
		Index:     0,
		Size:      int64(len(testData)),
		ObjectKey: "chunks/" + file.ID + "/0",
		Status:    model.ChunkStatusUploaded,
	}
	if err := chunkRepo.Create(ctx, chunk); err != nil {
		b.Fatalf("创建分块失败: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reader, _, _, err := fileService.DownloadFile(context.Background(), file.ID)
		if err != nil {
			b.Fatalf("下载文件失败: %v", err)
		}

		// 读取所有数据
		_, err = io.Copy(io.Discard, reader)
		reader.Close()
		if err != nil {
			b.Fatalf("读取文件数据失败: %v", err)
		}
	}
}

// BenchmarkFileService_DownloadFile_Medium 测试下载中等文件性能（10MB - 100MB）
func BenchmarkFileService_DownloadFile_Medium(b *testing.B) {
	db := setupBenchmarkDB(b)
	fileRepo := repository.NewFileRepository(db)
	chunkRepo := repository.NewChunkRepository(db)

	// 准备测试数据（50MB，5个分块）
	chunkSize := 10 * 1024 * 1024
	testData := make([]byte, chunkSize)
	mockStorage := &mockStorageWithData{data: testData}

	cfg := &config.Config{
		Upload: config.UploadConfig{
			ChunkSize:   int64(chunkSize),
			MaxFileSize: 100 * 1024 * 1024 * 1024,
		},
	}

	fileService := service.NewFileService(fileRepo, chunkRepo, mockStorage, cfg)

	// 创建测试文件（5个分块）
	ctx := context.Background()
	file := &model.File{
		Name:       "test.txt",
		Size:       int64(chunkSize * 5),
		MimeType:   "text/plain",
		ChunkCount: 5,
		Status:     model.FileStatusCompleted,
	}
	if err := fileRepo.Create(ctx, file); err != nil {
		b.Fatalf("创建文件失败: %v", err)
	}

	// 创建分块记录
	for i := 0; i < 5; i++ {
		chunk := &model.Chunk{
			FileID:    file.ID,
			Index:     i,
			Size:      int64(chunkSize),
			ObjectKey: "chunks/" + file.ID + "/" + fmt.Sprintf("%d", i),
			Status:    model.ChunkStatusUploaded,
		}
		if err := chunkRepo.Create(ctx, chunk); err != nil {
			b.Fatalf("创建分块失败: %v", err)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reader, _, _, err := fileService.DownloadFile(context.Background(), file.ID)
		if err != nil {
			b.Fatalf("下载文件失败: %v", err)
		}

		// 读取所有数据
		_, err = io.Copy(io.Discard, reader)
		reader.Close()
		if err != nil {
			b.Fatalf("读取文件数据失败: %v", err)
		}
	}
}
