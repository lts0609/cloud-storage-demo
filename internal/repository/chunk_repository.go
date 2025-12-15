package repository

import (
	"context"
	"demo/internal/model"

	"gorm.io/gorm"
)

// ChunkRepository 分块仓库接口
// 定义分块数据访问操作
type ChunkRepository interface {
	// Create 创建分块记录
	Create(ctx context.Context, chunk *model.Chunk) error

	// CreateBatch 批量创建分块记录
	CreateBatch(ctx context.Context, chunks []*model.Chunk) error

	// Update 更新分块记录
	Update(ctx context.Context, chunk *model.Chunk) error

	// GetByFileID 根据文件ID获取所有分块
	GetByFileID(ctx context.Context, fileID string) ([]*model.Chunk, error)

	// GetByFileIDAndIndex 根据文件ID和序号获取分块
	GetByFileIDAndIndex(ctx context.Context, fileID string, index int) (*model.Chunk, error)

	// DeleteByFileID 删除文件的所有分块记录
	DeleteByFileID(ctx context.Context, fileID string) error

	// HardDeleteByFileID 硬删除文件的所有分块记录
	HardDeleteByFileID(ctx context.Context, fileID string) error
}

// chunkRepository 分块仓库实现
type chunkRepository struct {
	db *gorm.DB
}

// NewChunkRepository 创建分块仓库实例
//
// 参数:
//   - db: GORM数据库实例
//
// 返回:
//   - ChunkRepository: 分块仓库接口
func NewChunkRepository(db *gorm.DB) ChunkRepository {
	return &chunkRepository{db: db}
}

// Create 创建分块记录
func (r *chunkRepository) Create(ctx context.Context, chunk *model.Chunk) error {
	return r.db.WithContext(ctx).Create(chunk).Error
}

// CreateBatch 批量创建分块记录
// 使用事务确保数据一致性
func (r *chunkRepository) CreateBatch(ctx context.Context, chunks []*model.Chunk) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, chunk := range chunks {
			if err := tx.Create(chunk).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// Update 更新分块记录
func (r *chunkRepository) Update(ctx context.Context, chunk *model.Chunk) error {
	return r.db.WithContext(ctx).Save(chunk).Error
}

// GetByFileID 根据文件ID获取所有分块
// 按Index字段升序排列
func (r *chunkRepository) GetByFileID(ctx context.Context, fileID string) ([]*model.Chunk, error) {
	var chunks []*model.Chunk
	err := r.db.WithContext(ctx).Where("file_id = ?", fileID).
		Order("`index` ASC").
		Find(&chunks).Error
	if err != nil {
		return nil, err
	}
	return chunks, nil
}

// GetByFileIDAndIndex 根据文件ID和序号获取分块
func (r *chunkRepository) GetByFileIDAndIndex(ctx context.Context, fileID string, index int) (*model.Chunk, error) {
	var chunk model.Chunk
	err := r.db.WithContext(ctx).Where("file_id = ? AND `index` = ?", fileID, index).First(&chunk).Error
	if err != nil {
		return nil, err
	}
	return &chunk, nil
}

// DeleteByFileID 删除文件的所有分块记录（软删除）
func (r *chunkRepository) DeleteByFileID(ctx context.Context, fileID string) error {
	return r.db.WithContext(ctx).Where("file_id = ?", fileID).Delete(&model.Chunk{}).Error
}

// HardDeleteByFileID 硬删除文件的所有分块记录
func (r *chunkRepository) HardDeleteByFileID(ctx context.Context, fileID string) error {
	return r.db.WithContext(ctx).Unscoped().Where("file_id = ?", fileID).Delete(&model.Chunk{}).Error
}
