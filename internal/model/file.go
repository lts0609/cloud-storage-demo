package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FileStatus 文件状态枚举
type FileStatus string

const (
	// FileStatusUploading 上传中
	FileStatusUploading FileStatus = "uploading"

	// FileStatusCompleted 已完成
	FileStatusCompleted FileStatus = "completed"

	// FileStatusDeleted 已删除
	FileStatusDeleted FileStatus = "deleted"
)

// File 文件模型
// 存储文件的元数据信息
type File struct {
	// ID 文件唯一标识符（UUID）
	ID string `gorm:"type:varchar(36);primaryKey" json:"id"`

	// Name 文件名
	Name string `gorm:"type:varchar(255);not null" json:"name"`

	// Size 文件大小（字节）
	Size int64 `gorm:"type:bigint;not null" json:"size"`

	// MimeType MIME类型
	MimeType string `gorm:"type:varchar(100)" json:"mime_type"`

	// ChunkCount 分块数量
	ChunkCount int `gorm:"type:int;not null;default:0" json:"chunk_count"`

	// Status 文件状态（uploading/completed/deleted）
	Status FileStatus `gorm:"type:varchar(20);not null;default:'uploading'" json:"status"`

	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt 更新时间
	UpdatedAt time.Time `json:"updated_at"`

	// DeletedAt 软删除时间（GORM自动管理）
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Chunks 关联的分块列表（一对多关系）
	Chunks []Chunk `gorm:"foreignKey:FileID;references:ID" json:"chunks,omitempty"`
}

// TableName 指定表名
func (File) TableName() string {
	return "files"
}

// BeforeCreate 创建前的钩子函数
// 自动生成UUID作为ID
func (f *File) BeforeCreate(tx *gorm.DB) error {
	if f.ID == "" {
		f.ID = uuid.New().String()
	}
	return nil
}

// IsCompleted 检查文件是否已完成上传
func (f *File) IsCompleted() bool {
	return f.Status == FileStatusCompleted
}

// IsUploading 检查文件是否正在上传
func (f *File) IsUploading() bool {
	return f.Status == FileStatusUploading
}

// IsDeleted 检查文件是否已删除
func (f *File) IsDeleted() bool {
	return f.Status == FileStatusDeleted
}
