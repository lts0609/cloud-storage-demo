package storage

import (
	"context"
	"io"
)

// Storage 对象存储接口
// 定义对象存储的基本操作，支持MinIO、OSS等实现
type Storage interface {
	// PutObject 上传对象到对象存储
	//
	// 参数:
	//   - ctx: 上下文对象，用于控制请求生命周期
	//   - objectKey: 对象键（唯一标识）
	//   - reader: 数据读取器
	//   - size: 对象大小（字节）
	//   - contentType: 内容类型（可选）
	//
	// 返回:
	//   - error: 上传失败时返回错误
	PutObject(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error

	// GetObject 从对象存储获取对象
	//
	// 参数:
	//   - ctx: 上下文对象
	//   - objectKey: 对象键
	//
	// 返回:
	//   - io.ReadCloser: 对象数据读取器，使用完毕后需要关闭
	//   - error: 获取失败时返回错误
	GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error)

	// DeleteObject 从对象存储删除对象
	//
	// 参数:
	//   - ctx: 上下文对象
	//   - objectKey: 对象键
	//
	// 返回:
	//   - error: 删除失败时返回错误
	DeleteObject(ctx context.Context, objectKey string) error

	// DeleteObjects 批量删除对象
	//
	// 参数:
	//   - ctx: 上下文对象
	//   - objectKeys: 对象键列表
	//
	// 返回:
	//   - error: 删除失败时返回错误（部分失败也会返回错误）
	DeleteObjects(ctx context.Context, objectKeys []string) error

	// ObjectExists 检查对象是否存在
	//
	// 参数:
	//   - ctx: 上下文对象
	//   - objectKey: 对象键
	//
	// 返回:
	//   - bool: 对象是否存在
	//   - error: 检查失败时返回错误
	ObjectExists(ctx context.Context, objectKey string) (bool, error)
}
