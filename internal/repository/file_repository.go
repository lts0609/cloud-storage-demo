package repository

import (
	"context"
	"demo/internal/model"

	"gorm.io/gorm"
)

// FileRepository 文件仓库接口
// 定义文件数据访问操作
type FileRepository interface {
	// Create 创建文件记录
	Create(ctx context.Context, file *model.File) error

	// GetByID 根据ID获取文件
	GetByID(ctx context.Context, id string) (*model.File, error)

	// GetByIDWithChunks 根据ID获取文件及其所有分块
	GetByIDWithChunks(ctx context.Context, id string) (*model.File, error)

	// List 获取文件列表（分页）
	List(ctx context.Context, page, pageSize int) ([]*model.File, int64, error)

	// Update 更新文件记录
	Update(ctx context.Context, file *model.File) error

	// Delete 删除文件记录（软删除）
	Delete(ctx context.Context, id string) error

	// HardDelete 硬删除文件记录
	HardDelete(ctx context.Context, id string) error

	// WithTransaction 在事务中执行操作
	WithTransaction(ctx context.Context, fn func(*gorm.DB) error) error
}

// fileRepository 文件仓库实现
type fileRepository struct {
	db *gorm.DB
}

// NewFileRepository 创建文件仓库实例
//
// 参数:
//   - db: GORM数据库实例
//
// 返回:
//   - FileRepository: 文件仓库接口
func NewFileRepository(db *gorm.DB) FileRepository {
	return &fileRepository{db: db}
}

// Create 创建文件记录
func (r *fileRepository) Create(ctx context.Context, file *model.File) error {
	return r.db.WithContext(ctx).Create(file).Error
}

// GetByID 根据ID获取文件
func (r *fileRepository) GetByID(ctx context.Context, id string) (*model.File, error) {
	var file model.File
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&file).Error
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// GetByIDWithChunks 根据ID获取文件及其所有分块
// 分块按Index字段升序排列
func (r *fileRepository) GetByIDWithChunks(ctx context.Context, id string) (*model.File, error) {
	var file model.File
	err := r.db.WithContext(ctx).Preload("Chunks", func(db *gorm.DB) *gorm.DB {
		return db.Order("`index` ASC")
	}).Where("id = ?", id).First(&file).Error
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// List 获取文件列表（分页）
// 按创建时间倒序排列
//
// 参数:
//   - ctx: 上下文对象
//   - page: 页码（从1开始）
//   - pageSize: 每页大小
//
// 返回:
//   - []*model.File: 文件列表
//   - int64: 总记录数
//   - error: 查询失败时返回错误
func (r *fileRepository) List(ctx context.Context, page, pageSize int) ([]*model.File, int64, error) {
	var files []*model.File
	var total int64

	// 计算偏移量
	offset := (page - 1) * pageSize

	// 查询总数
	if err := r.db.WithContext(ctx).Model(&model.File{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询列表
	err := r.db.WithContext(ctx).Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&files).Error

	if err != nil {
		return nil, 0, err
	}

	return files, total, nil
}

// Update 更新文件记录
func (r *fileRepository) Update(ctx context.Context, file *model.File) error {
	return r.db.WithContext(ctx).Save(file).Error
}

// Delete 删除文件记录（软删除）
func (r *fileRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.File{}, "id = ?", id).Error
}

// HardDelete 硬删除文件记录
func (r *fileRepository) HardDelete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&model.File{}, "id = ?", id).Error
}

// WithTransaction 在事务中执行操作
func (r *fileRepository) WithTransaction(ctx context.Context, fn func(*gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(fn)
}
