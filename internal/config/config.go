package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config 应用配置结构体
// 包含服务器、数据库和对象存储的所有配置项
type Config struct {
	// Server 服务器配置
	Server ServerConfig

	// MySQL 数据库配置
	MySQL MySQLConfig

	// MinIO 对象存储配置
	MinIO MinIOConfig

	// Upload 上传相关配置
	Upload UploadConfig
}

// ServerConfig 服务器配置
type ServerConfig struct {
	// Port 服务监听端口
	Port int
}

// MySQLConfig MySQL数据库配置
type MySQLConfig struct {
	// Host 数据库主机地址
	Host string

	// Port 数据库端口
	Port int

	// User 数据库用户名
	User string

	// Password 数据库密码
	Password string

	// Database 数据库名称
	Database string

	// MaxOpenConns 最大打开连接数
	MaxOpenConns int

	// MaxIdleConns 最大空闲连接数
	MaxIdleConns int

	// ConnMaxLifetime 连接最大生存时间
	ConnMaxLifetime time.Duration
}

// MinIOConfig MinIO对象存储配置
type MinIOConfig struct {
	// Endpoint MinIO服务端点
	Endpoint string

	// AccessKey 访问密钥ID
	AccessKey string

	// SecretKey 访问密钥
	SecretKey string

	// Bucket 存储桶名称
	Bucket string

	// UseSSL 是否使用SSL
	UseSSL bool

	// Region 区域（可选）
	Region string
}

// UploadConfig 上传相关配置
type UploadConfig struct {
	// ChunkSize 分块大小（字节），默认10MB
	ChunkSize int64

	// MaxFileSize 最大文件大小（字节），默认10GB
	MaxFileSize int64

	// MaxConcurrentUploads 最大并发上传数
	MaxConcurrentUploads int
}

// Load 加载配置
// 从环境变量或.env文件加载配置，如果.env文件不存在则只从环境变量读取
//
// 返回:
//   - *Config: 配置对象
//   - error: 加载失败时返回错误
func Load() (*Config, error) {
	// 尝试加载.env文件（如果存在）
	_ = godotenv.Load()

	cfg := &Config{}

	// 加载服务器配置
	if err := cfg.loadServerConfig(); err != nil {
		return nil, fmt.Errorf("加载服务器配置失败: %w", err)
	}

	// 加载MySQL配置
	if err := cfg.loadMySQLConfig(); err != nil {
		return nil, fmt.Errorf("加载MySQL配置失败: %w", err)
	}

	// 加载MinIO配置
	if err := cfg.loadMinIOConfig(); err != nil {
		return nil, fmt.Errorf("加载MinIO配置失败: %w", err)
	}

	// 加载上传配置
	if err := cfg.loadUploadConfig(); err != nil {
		return nil, fmt.Errorf("加载上传配置失败: %w", err)
	}

	return cfg, nil
}

// loadServerConfig 加载服务器配置
func (c *Config) loadServerConfig() error {
	port, err := getEnvInt("SERVER_PORT", 8080)
	if err != nil {
		return err
	}
	c.Server.Port = port
	return nil
}

// loadMySQLConfig 加载MySQL配置
func (c *Config) loadMySQLConfig() error {
	c.MySQL.Host = getEnvString("MYSQL_HOST", "localhost")

	port, err := getEnvInt("MYSQL_PORT", 3306)
	if err != nil {
		return err
	}
	c.MySQL.Port = port

	c.MySQL.User = getEnvString("MYSQL_USER", "root")
	c.MySQL.Password = getEnvString("MYSQL_PASSWORD", "123456")
	c.MySQL.Database = getEnvString("MYSQL_DATABASE", "cloud_storage")

	maxOpenConns, err := getEnvInt("MYSQL_MAX_OPEN_CONNS", 100)
	if err != nil {
		return err
	}
	c.MySQL.MaxOpenConns = maxOpenConns

	maxIdleConns, err := getEnvInt("MYSQL_MAX_IDLE_CONNS", 10)
	if err != nil {
		return err
	}
	c.MySQL.MaxIdleConns = maxIdleConns

	// 连接最大生存时间，默认1小时
	connMaxLifetime, err := getEnvInt("MYSQL_CONN_MAX_LIFETIME", 3600)
	if err != nil {
		return err
	}
	c.MySQL.ConnMaxLifetime = time.Duration(connMaxLifetime) * time.Second

	return nil
}

// loadMinIOConfig 加载MinIO配置
func (c *Config) loadMinIOConfig() error {
	c.MinIO.Endpoint = getEnvString("MINIO_ENDPOINT", "localhost:9000")
	c.MinIO.AccessKey = getEnvString("MINIO_ACCESS_KEY", "minioadmin")
	c.MinIO.SecretKey = getEnvString("MINIO_SECRET_KEY", "minioadmin")
	c.MinIO.Bucket = getEnvString("MINIO_BUCKET", "files")
	c.MinIO.UseSSL = getEnvBool("MINIO_USE_SSL", false)
	c.MinIO.Region = getEnvString("MINIO_REGION", "")

	return nil
}

// loadUploadConfig 加载上传配置
func (c *Config) loadUploadConfig() error {
	// 分块大小，默认10MB (10485760字节)
	chunkSize, err := getEnvInt64("CHUNK_SIZE", 10485760)
	if err != nil {
		return err
	}
	c.Upload.ChunkSize = chunkSize

	// 最大文件大小，默认10GB (10737418240字节)
	maxFileSize, err := getEnvInt64("MAX_FILE_SIZE", 10737418240)
	if err != nil {
		return err
	}
	c.Upload.MaxFileSize = maxFileSize

	// 最大并发上传数，默认10
	maxConcurrent, err := getEnvInt("MAX_CONCURRENT_UPLOADS", 10)
	if err != nil {
		return err
	}
	c.Upload.MaxConcurrentUploads = maxConcurrent

	return nil
}

// DSN 返回MySQL数据源名称
// 格式: user:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local
func (c *MySQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.User, c.Password, c.Host, c.Port, c.Database)
}

// Validate 验证配置的有效性
// 检查所有必需的配置项是否已设置
//
// 返回:
//   - error: 配置无效时返回错误
func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("服务器端口无效: %d", c.Server.Port)
	}

	if c.MySQL.Host == "" {
		return fmt.Errorf("MySQL主机地址不能为空")
	}

	if c.MySQL.User == "" {
		return fmt.Errorf("MySQL用户名不能为空")
	}

	if c.MySQL.Database == "" {
		return fmt.Errorf("MySQL数据库名不能为空")
	}

	if c.MinIO.Endpoint == "" {
		return fmt.Errorf("MinIO端点不能为空")
	}

	if c.MinIO.AccessKey == "" {
		return fmt.Errorf("MinIO访问密钥不能为空")
	}

	if c.MinIO.SecretKey == "" {
		return fmt.Errorf("MinIO密钥不能为空")
	}

	if c.MinIO.Bucket == "" {
		return fmt.Errorf("MinIO存储桶名称不能为空")
	}

	if c.Upload.ChunkSize <= 0 {
		return fmt.Errorf("分块大小必须大于0")
	}

	if c.Upload.MaxFileSize <= 0 {
		return fmt.Errorf("最大文件大小必须大于0")
	}

	if c.Upload.MaxConcurrentUploads <= 0 {
		return fmt.Errorf("最大并发上传数必须大于0")
	}

	return nil
}

// getEnvString 从环境变量获取字符串值
// 如果环境变量不存在，返回默认值
func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt 从环境变量获取整数值
// 如果环境变量不存在或解析失败，返回默认值或错误
func getEnvInt(key string, defaultValue int) (int, error) {
	if value := os.Getenv(key); value != "" {
		intValue, err := strconv.Atoi(value)
		if err != nil {
			return 0, fmt.Errorf("环境变量 %s 的值 %s 不是有效的整数: %w", key, value, err)
		}
		return intValue, nil
	}
	return defaultValue, nil
}

// getEnvInt64 从环境变量获取int64值
// 如果环境变量不存在或解析失败，返回默认值或错误
func getEnvInt64(key string, defaultValue int64) (int64, error) {
	if value := os.Getenv(key); value != "" {
		intValue, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("环境变量 %s 的值 %s 不是有效的整数: %w", key, value, err)
		}
		return intValue, nil
	}
	return defaultValue, nil
}

// getEnvBool 从环境变量获取布尔值
// 如果环境变量不存在，返回默认值
// 支持的值: "true", "1", "yes", "on" (不区分大小写) 为true，其他为false
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		boolValue, err := strconv.ParseBool(value)
		if err != nil {
			// 如果解析失败，尝试自定义解析
			switch value {
			case "1", "yes", "on", "YES", "ON":
				return true
			case "0", "no", "off", "NO", "OFF":
				return false
			default:
				return defaultValue
			}
		}
		return boolValue
	}
	return defaultValue
}
