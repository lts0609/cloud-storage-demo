#!/bin/bash

# 网盘项目部署脚本
# 用于在ECS上部署应用

set -e

echo "开始部署网盘项目..."

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "错误: 未找到Go环境，请先安装Go"
    exit 1
fi

# 检查MySQL
if ! command -v mysql &> /dev/null; then
    echo "警告: 未找到MySQL客户端，请确保MySQL已安装并运行"
fi

# 构建应用
echo "正在构建应用..."
go build -o cloud-storage cmd/server/main.go

if [ $? -ne 0 ]; then
    echo "错误: 构建失败"
    exit 1
fi

echo "构建成功: cloud-storage"

# 检查配置文件
if [ ! -f .env ]; then
    echo "警告: 未找到.env文件，将使用默认配置"
    echo "请确保环境变量已正确设置"
fi

# 运行数据库迁移（如果需要）
echo "检查数据库连接..."
# 这里可以添加数据库迁移逻辑

echo "部署完成！"
echo "运行应用: ./cloud-storage"
echo "或使用systemd服务: systemctl start cloud-storage"

