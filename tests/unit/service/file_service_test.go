package service_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"testing"

	"demo/internal/config"
	"demo/internal/model"
	"demo/internal/repository"
	"demo/internal/service"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// fakeStorage 是一个内存实现的 Storage，用于单测验证 UploadFile 的分块上传逻辑
type fakeStorage struct {
	objects map[string][]byte
}

func newFakeStorage() *fakeStorage {
	return &fakeStorage{
		objects: make(map[string][]byte),
	}
}

func (s *fakeStorage) PutObject(_ context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	// 简单校验：读取到的数据大小应与声明的 size 一致
	if int64(len(data)) != size {
		return fmt.Errorf("PutObject size mismatch: expected %d, got %d", size, len(data))
	}
	s.objects[objectKey] = data
	return nil
}

func (s *fakeStorage) GetObject(_ context.Context, objectKey string) (io.ReadCloser, error) {
	data, ok := s.objects[objectKey]
	if !ok {
		return nil, fmt.Errorf("object not found: %s", objectKey)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s *fakeStorage) DeleteObject(_ context.Context, objectKey string) error {
	delete(s.objects, objectKey)
	return nil
}

func (s *fakeStorage) DeleteObjects(_ context.Context, objectKeys []string) error {
	for _, k := range objectKeys {
		delete(s.objects, k)
	}
	return nil
}

func (s *fakeStorage) ObjectExists(_ context.Context, objectKey string) (bool, error) {
	_, ok := s.objects[objectKey]
	return ok, nil
}

// TestFileService_UploadFile_SingleInterface 测试单接口上传流程（自动分块 + 状态标记）
func TestFileService_UploadFile_SingleInterface(t *testing.T) {
	t.Parallel()

	// 使用内存 SQLite 数据库，避免依赖真实 MySQL
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开内存数据库失败: %v", err)
	}

	// 初始化表结构
	if err := db.AutoMigrate(&model.File{}, &model.Chunk{}); err != nil {
		t.Fatalf("AutoMigrate 失败: %v", err)
	}

	fileRepo := repository.NewFileRepository(db)
	chunkRepo := repository.NewChunkRepository(db)
	fStorage := newFakeStorage()

	// 配置：分块大小设为 4 字节，方便测试多块场景
	cfg := &config.Config{
		Upload: config.UploadConfig{
			ChunkSize:            4,                // 4 字节一块
			MaxFileSize:          1024 * 1024 * 10, // 10MB
			MaxConcurrentUploads: 4,
		},
	}

	svc := service.NewFileService(fileRepo, chunkRepo, fStorage, cfg)

	// 构造一个 10 字节的文件数据，按 4 字节分块应得到 3 个块：4 + 4 + 2
	data := []byte("helloworld") // len=10
	if len(data) != 10 {
		t.Fatalf("测试数据长度错误，期望 10，实际 %d", len(data))
	}

	ctx := context.Background()
	file, err := svc.UploadFile(ctx, "test.txt", int64(len(data)), "text/plain", bytes.NewReader(data))
	if err != nil {
		t.Fatalf("UploadFile 返回错误: %v", err)
	}

	// 验证文件元数据
	if file.Size != int64(len(data)) {
		t.Errorf("文件大小不匹配: 期望 %d, 实际 %d", len(data), file.Size)
	}
	if file.ChunkCount != 3 {
		t.Errorf("分块数量不匹配: 期望 %d, 实际 %d", 3, file.ChunkCount)
	}
	if !file.IsCompleted() {
		t.Errorf("文件状态应为 completed，实际为 %s", file.Status)
	}

	// 从仓库读取分块，验证分块元数据和状态
	chunks, err := chunkRepo.GetByFileID(ctx, file.ID)
	if err != nil {
		t.Fatalf("获取分块列表失败: %v", err)
	}
	if len(chunks) != 3 {
		t.Fatalf("分块数量不匹配: 期望 %d, 实际 %d", 3, len(chunks))
	}

	expectSizes := []int64{4, 4, 2}
	offset := 0
	for i, chunk := range chunks {
		if chunk.Index != i {
			t.Errorf("分块 Index 不匹配: 期望 %d, 实际 %d", i, chunk.Index)
		}
		if chunk.Size != expectSizes[i] {
			t.Errorf("分块大小不匹配 [index=%d]: 期望 %d, 实际 %d", i, expectSizes[i], chunk.Size)
		}
		if !chunk.IsUploaded() {
			t.Errorf("分块状态应为 uploaded [index=%d]，实际为 %s", i, chunk.Status)
		}

		// 验证对象存储中的数据与源数据对应分片一致
		objData, ok := fStorage.objects[chunk.ObjectKey]
		if !ok {
			t.Errorf("对象存储中缺少分块数据 [key=%s]", chunk.ObjectKey)
			continue
		}

		end := offset + int(chunk.Size)
		if end > len(data) {
			t.Fatalf("计算分片范围越界: offset=%d, size=%d", offset, chunk.Size)
		}
		expectSlice := data[offset:end]
		if !bytes.Equal(expectSlice, objData) {
			t.Errorf("分块数据不匹配 [index=%d]", i)
		}
		offset = end
	}
}
