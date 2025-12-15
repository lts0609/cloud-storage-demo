package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"demo/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinIOStorage MinIO对象存储实现
// 实现Storage接口，提供基于MinIO的对象存储功能
type MinIOStorage struct {
	// client MinIO客户端
	client *minio.Client

	// bucket 存储桶名称
	bucket string
}

// NewMinIOStorage 创建MinIO存储实例
// 初始化MinIO客户端并确保存储桶存在
//
// 参数:
//   - cfg: MinIO配置
//
// 返回:
//   - *MinIOStorage: MinIO存储实例
//   - error: 初始化失败时返回错误
func NewMinIOStorage(cfg *config.MinIOConfig) (*MinIOStorage, error) {
	// 创建MinIO客户端
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("创建MinIO客户端失败: %w", err)
	}

	storage := &MinIOStorage{
		client: client,
		bucket: cfg.Bucket,
	}

	// 确保存储桶存在
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("检查存储桶是否存在失败: %w", err)
	}

	if !exists {
		// 创建存储桶
		err = client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{
			Region: cfg.Region,
		})
		if err != nil {
			return nil, fmt.Errorf("创建存储桶失败: %w", err)
		}
	}

	return storage, nil
}

// PutObject 上传对象到MinIO
// 实现Storage接口的PutObject方法
func (s *MinIOStorage) PutObject(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	// 设置上传选项
	opts := minio.PutObjectOptions{
		ContentType: contentType,
	}

	// 上传对象
	_, err := s.client.PutObject(ctx, s.bucket, objectKey, reader, size, opts)
	if err != nil {
		return fmt.Errorf("上传对象到MinIO失败 [%s]: %w", objectKey, err)
	}

	return nil
}

// GetObject 从MinIO获取对象
// 实现Storage接口的GetObject方法
func (s *MinIOStorage) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	// 获取对象
	object, err := s.client.GetObject(ctx, s.bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("从MinIO获取对象失败 [%s]: %w", objectKey, err)
	}

	return object, nil
}

// DeleteObject 从MinIO删除对象
// 实现Storage接口的DeleteObject方法
func (s *MinIOStorage) DeleteObject(ctx context.Context, objectKey string) error {
	// 删除对象
	err := s.client.RemoveObject(ctx, s.bucket, objectKey, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("从MinIO删除对象失败 [%s]: %w", objectKey, err)
	}

	return nil
}

// DeleteObjects 批量删除MinIO对象
// 实现Storage接口的DeleteObjects方法
func (s *MinIOStorage) DeleteObjects(ctx context.Context, objectKeys []string) error {
	// 创建删除通道
	objectsCh := make(chan minio.ObjectInfo, len(objectKeys))

	// 启动goroutine发送要删除的对象
	go func() {
		defer close(objectsCh)
		for _, key := range objectKeys {
			objectsCh <- minio.ObjectInfo{
				Key: key,
			}
		}
	}()

	// 批量删除对象
	errorCh := s.client.RemoveObjects(ctx, s.bucket, objectsCh, minio.RemoveObjectsOptions{})

	// 检查删除错误
	var errors []error
	for err := range errorCh {
		if err.Err != nil {
			errors = append(errors, fmt.Errorf("删除对象失败 [%s]: %w", err.ObjectName, err.Err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("批量删除对象时发生错误: %v", errors)
	}

	return nil
}

// ObjectExists 检查MinIO对象是否存在
// 实现Storage接口的ObjectExists方法
func (s *MinIOStorage) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	// 获取对象信息
	_, err := s.client.StatObject(ctx, s.bucket, objectKey, minio.StatObjectOptions{})
	if err != nil {
		// 检查是否是对象不存在的错误
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return false, nil
		}
		return false, fmt.Errorf("检查对象是否存在失败 [%s]: %w", objectKey, err)
	}

	return true, nil
}
