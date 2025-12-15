package repository_test

import (
	"context"
	"testing"

	"demo/internal/model"
	"demo/internal/repository"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB 设置测试数据库
func setupTestDB(t *testing.T) *gorm.DB {
	// 使用SQLite内存数据库进行测试
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("创建测试数据库失败: %v", err)
	}

	// 执行迁移
	if err := db.AutoMigrate(&model.File{}, &model.Chunk{}); err != nil {
		t.Fatalf("数据库迁移失败: %v", err)
	}

	return db
}

// TestFileRepository_Create 测试创建文件记录
func TestFileRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewFileRepository(db)
	ctx := context.Background()

	file := &model.File{
		Name:       "test.txt",
		Size:       1024,
		MimeType:   "text/plain",
		ChunkCount: 1,
		Status:     model.FileStatusUploading,
	}

	err := repo.Create(ctx, file)
	if err != nil {
		t.Fatalf("创建文件记录失败: %v", err)
	}

	if file.ID == "" {
		t.Error("文件ID应该被自动生成")
	}
}

// TestFileRepository_GetByID 测试根据ID获取文件
func TestFileRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewFileRepository(db)
	ctx := context.Background()

	// 创建测试文件
	file := &model.File{
		Name:       "test.txt",
		Size:       1024,
		MimeType:   "text/plain",
		ChunkCount: 1,
		Status:     model.FileStatusUploading,
	}
	if err := repo.Create(ctx, file); err != nil {
		t.Fatalf("创建文件记录失败: %v", err)
	}

	// 获取文件
	retrieved, err := repo.GetByID(ctx, file.ID)
	if err != nil {
		t.Fatalf("获取文件失败: %v", err)
	}

	if retrieved.ID != file.ID {
		t.Errorf("文件ID不匹配: 期望 %s, 实际 %s", file.ID, retrieved.ID)
	}

	if retrieved.Name != file.Name {
		t.Errorf("文件名不匹配: 期望 %s, 实际 %s", file.Name, retrieved.Name)
	}
}

// TestFileRepository_List 测试获取文件列表
func TestFileRepository_List(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewFileRepository(db)
	ctx := context.Background()

	// 创建多个测试文件
	for i := 0; i < 5; i++ {
		file := &model.File{
			Name:       "test.txt",
			Size:       1024,
			MimeType:   "text/plain",
			ChunkCount: 1,
			Status:     model.FileStatusUploading,
		}
		if err := repo.Create(ctx, file); err != nil {
			t.Fatalf("创建文件记录失败: %v", err)
		}
	}

	// 获取文件列表
	files, total, err := repo.List(ctx, 1, 10)
	if err != nil {
		t.Fatalf("获取文件列表失败: %v", err)
	}

	if total != 5 {
		t.Errorf("总记录数不匹配: 期望 5, 实际 %d", total)
	}

	if len(files) != 5 {
		t.Errorf("文件数量不匹配: 期望 5, 实际 %d", len(files))
	}
}

// TestFileRepository_Update 测试更新文件记录
func TestFileRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewFileRepository(db)
	ctx := context.Background()

	// 创建测试文件
	file := &model.File{
		Name:       "test.txt",
		Size:       1024,
		MimeType:   "text/plain",
		ChunkCount: 1,
		Status:     model.FileStatusUploading,
	}
	if err := repo.Create(ctx, file); err != nil {
		t.Fatalf("创建文件记录失败: %v", err)
	}

	// 更新文件状态
	file.Status = model.FileStatusCompleted
	if err := repo.Update(ctx, file); err != nil {
		t.Fatalf("更新文件记录失败: %v", err)
	}

	// 验证更新
	retrieved, err := repo.GetByID(ctx, file.ID)
	if err != nil {
		t.Fatalf("获取文件失败: %v", err)
	}

	if retrieved.Status != model.FileStatusCompleted {
		t.Errorf("文件状态不匹配: 期望 %s, 实际 %s", model.FileStatusCompleted, retrieved.Status)
	}
}

// TestFileRepository_Delete 测试删除文件记录
func TestFileRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewFileRepository(db)
	ctx := context.Background()

	// 创建测试文件
	file := &model.File{
		Name:       "test.txt",
		Size:       1024,
		MimeType:   "text/plain",
		ChunkCount: 1,
		Status:     model.FileStatusUploading,
	}
	if err := repo.Create(ctx, file); err != nil {
		t.Fatalf("创建文件记录失败: %v", err)
	}

	// 删除文件
	if err := repo.Delete(ctx, file.ID); err != nil {
		t.Fatalf("删除文件记录失败: %v", err)
	}

	// 验证删除（软删除，应该查询不到）
	_, err := repo.GetByID(ctx, file.ID)
	if err == nil {
		t.Error("文件应该已被删除")
	}
}
