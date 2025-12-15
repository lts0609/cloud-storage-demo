package model

import (
	"fmt"

	"demo/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// InitDB 初始化数据库连接
// 根据配置创建数据库连接，并执行自动迁移
//
// 参数:
//   - cfg: 应用配置对象
//
// 返回:
//   - error: 初始化失败时返回错误
func InitDB(cfg *config.Config) error {
	// 构建数据源名称
	dsn := cfg.MySQL.DSN()

	// 配置GORM日志级别
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		return fmt.Errorf("连接数据库失败: %w", err)
	}

	// 获取底层sql.DB以配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取数据库实例失败: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxOpenConns(cfg.MySQL.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.MySQL.ConnMaxLifetime)

	// 测试连接
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("数据库连接测试失败: %w", err)
	}

	// 执行自动迁移
	if err := AutoMigrate(db); err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	DB = db
	return nil
}

// AutoMigrate 执行数据库自动迁移
// 创建或更新表结构以匹配模型定义
//
// 参数:
//   - db: GORM数据库实例
//
// 返回:
//   - error: 迁移失败时返回错误
func AutoMigrate(db *gorm.DB) error {
	// 迁移File表
	if err := db.AutoMigrate(&File{}); err != nil {
		return fmt.Errorf("迁移File表失败: %w", err)
	}

	// 迁移Chunk表
	if err := db.AutoMigrate(&Chunk{}); err != nil {
		return fmt.Errorf("迁移Chunk表失败: %w", err)
	}

	return nil
}

// CloseDB 关闭数据库连接
// 释放数据库连接资源
func CloseDB() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}
