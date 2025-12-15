package benchmark

import (
	"bytes"
	"context"
	"io"
	"sync"
	"testing"

	"demo/internal/config"
	"demo/internal/model"
	"demo/internal/repository"
	"demo/internal/service"
)

// BenchmarkFileService_ConcurrentUpload 测试并发上传性能
func BenchmarkFileService_ConcurrentUpload(b *testing.B) {
	db := setupBenchmarkDB(b)
	fileRepo := repository.NewFileRepository(db)
	chunkRepo := repository.NewChunkRepository(db)
	mockStorage := &mockStorageConcurrent{}

	cfg := &config.Config{
		Upload: config.UploadConfig{
			ChunkSize:            10 * 1024 * 1024,
			MaxFileSize:          100 * 1024 * 1024 * 1024,
			MaxConcurrentUploads: 10,
		},
	}

	fileService := service.NewFileService(fileRepo, chunkRepo, mockStorage, cfg)

	// 准备测试数据
	chunkData := make([]byte, 10*1024*1024)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			// 初始化上传
			uploadInfo, err := fileService.InitUpload(context.Background(), "test.txt", 100*1024*1024, "text/plain")
			if err != nil {
				b.Fatalf("初始化上传失败: %v", err)
			}

			// 并发上传所有分块
			var wg sync.WaitGroup
			for i := 0; i < len(uploadInfo.Chunks); i++ {
				wg.Add(1)
				go func(index int) {
					defer wg.Done()
					reader := bytes.NewReader(chunkData)
					if err := fileService.UploadChunk(context.Background(), uploadInfo.FileID, index, reader, int64(len(chunkData))); err != nil {
						b.Errorf("上传分块失败: %v", err)
					}
				}(i)
			}
			wg.Wait()

			// 完成上传
			if err := fileService.CompleteUpload(context.Background(), uploadInfo.FileID); err != nil {
				b.Errorf("完成上传失败: %v", err)
			}
		}
	})
}

// BenchmarkFileService_ConcurrentDownload 测试并发下载性能
func BenchmarkFileService_ConcurrentDownload(b *testing.B) {
	db := setupBenchmarkDB(b)
	fileRepo := repository.NewFileRepository(db)
	chunkRepo := repository.NewChunkRepository(db)

	// 准备测试数据
	testData := make([]byte, 10*1024*1024)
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
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			reader, _, _, err := fileService.DownloadFile(context.Background(), file.ID)
			if err != nil {
				b.Errorf("下载文件失败: %v", err)
				continue
			}

			_, err = io.Copy(io.Discard, reader)
			reader.Close()
			if err != nil {
				b.Errorf("读取文件数据失败: %v", err)
			}
		}
	})
}
