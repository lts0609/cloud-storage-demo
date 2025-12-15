package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ChunkStatus 分块状态枚举
type ChunkStatus string

const (
	// ChunkStatusPending 待上传
	ChunkStatusPending ChunkStatus = "pending"

	// ChunkStatusUploaded 已上传
	ChunkStatusUploaded ChunkStatus = "uploaded"
)

// Chunk 分块模型
// 存储文件分块的元数据信息
type Chunk struct {
	// ID 分块唯一标识符（UUID）
	ID string `gorm:"type:varchar(36);primaryKey" json:"id"`

	// FileID 关联的文件ID（外键）
	FileID string `gorm:"type:varchar(36);not null;index" json:"file_id"`

	// Index 分块序号（从0开始）
	Index int `gorm:"type:int;not null" json:"index"`

	// Size 分块大小（字节）
	Size int64 `gorm:"type:bigint;not null" json:"size"`

	// ObjectKey MinIO对象存储键
	// 格式: chunks/{fileID}/{chunkIndex}
	ObjectKey string `gorm:"type:varchar(500);not null;uniqueIndex" json:"object_key"`

	// Status 分块状态（pending/uploaded）
	Status ChunkStatus `gorm:"type:varchar(20);not null;default:'pending'" json:"status"`

	// Checksum 校验和（MD5，可选）
	Checksum string `gorm:"type:varchar(32)" json:"checksum,omitempty"`

	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt 更新时间
	UpdatedAt time.Time `json:"updated_at"`

	// File 关联的文件（多对一关系）
	File File `gorm:"foreignKey:FileID;references:ID" json:"file,omitempty"`
}

// TableName 指定表名
func (Chunk) TableName() string {
	return "chunks"
}

// BeforeCreate 创建前的钩子函数
// 自动生成UUID作为ID，设置默认状态
func (c *Chunk) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	if c.Status == "" {
		c.Status = ChunkStatusPending
	}
	return nil
}

// IsUploaded 检查分块是否已上传
func (c *Chunk) IsUploaded() bool {
	return c.Status == ChunkStatusUploaded
}
