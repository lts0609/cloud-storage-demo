package benchmark

import (
	"bytes"
	"context"
	"io"
	"sync"
	"testing"

	"demo/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupBenchmarkDB 设置性能测试数据库
func setupBenchmarkDB(b *testing.B) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		b.Fatalf("创建测试数据库失败: %v", err)
	}

	if err := db.AutoMigrate(&model.File{}, &model.Chunk{}); err != nil {
		b.Fatalf("数据库迁移失败: %v", err)
	}

	return db
}

// mockStorage 模拟对象存储（用于性能测试）
type mockStorage struct{}

func (m *mockStorage) PutObject(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	// 模拟上传：读取所有数据并丢弃
	_, err := io.Copy(io.Discard, reader)
	return err
}

func (m *mockStorage) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	// 返回空数据
	return io.NopCloser(bytes.NewReader([]byte{})), nil
}

func (m *mockStorage) DeleteObject(ctx context.Context, objectKey string) error {
	return nil
}

func (m *mockStorage) DeleteObjects(ctx context.Context, objectKeys []string) error {
	return nil
}

func (m *mockStorage) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	return true, nil
}

// mockStorageWithData 模拟对象存储（返回测试数据）
type mockStorageWithData struct {
	data []byte
}

func (m *mockStorageWithData) PutObject(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	return nil
}

func (m *mockStorageWithData) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(m.data)), nil
}

func (m *mockStorageWithData) DeleteObject(ctx context.Context, objectKey string) error {
	return nil
}

func (m *mockStorageWithData) DeleteObjects(ctx context.Context, objectKeys []string) error {
	return nil
}

func (m *mockStorageWithData) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	return true, nil
}

// mockStorageConcurrent 模拟对象存储（支持并发）
type mockStorageConcurrent struct {
	mu sync.Mutex
}

func (m *mockStorageConcurrent) PutObject(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, err := io.Copy(io.Discard, reader)
	return err
}

func (m *mockStorageConcurrent) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader([]byte{})), nil
}

func (m *mockStorageConcurrent) DeleteObject(ctx context.Context, objectKey string) error {
	return nil
}

func (m *mockStorageConcurrent) DeleteObjects(ctx context.Context, objectKeys []string) error {
	return nil
}

func (m *mockStorageConcurrent) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	return true, nil
}
