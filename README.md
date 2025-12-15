# 网盘项目 Demo

基于Go语言实现的网盘系统，支持大文件分块上传和下载，使用MySQL存储元数据，MinIO作为对象存储。

## 功能特性

- ✅ 文件分块上传（支持大文件）
- ✅ 并行上传分块（提高上传速度）
- ✅ 流式下载（按顺序组装分块）
- ✅ 文件列表查询（分页）
- ✅ 文件删除（同时删除元数据和对象存储中的分块）
- ✅ 完善的错误处理和日志记录
- ✅ 单元测试和性能测试

## 技术栈

- **后端框架**: Gin
- **数据库**: MySQL（存储文件元数据和分块信息）
- **对象存储**: MinIO（兼容S3协议）
- **ORM**: GORM
- **语言**: Go 1.23+

## 项目结构

```
demo/
├── cmd/
│   └── server/
│       └── main.go          # 应用入口
├── internal/
│   ├── config/              # 配置管理
│   ├── handler/             # HTTP处理器
│   ├── service/             # 业务逻辑层
│   ├── repository/          # 数据访问层
│   ├── model/               # 数据模型
│   ├── storage/             # 对象存储封装
│   └── middleware/          # 中间件
├── tests/
│   ├── unit/                # 单元测试
│   └── benchmark/           # 性能测试
├── scripts/                 # 部署脚本
└── README.md
```

## 快速开始

### 1. 环境要求

- Go 1.23+
- MySQL 5.7+
- MinIO（可选，可使用Docker运行）

### 2. 安装依赖

```bash
go mod download
```

### 3. 配置环境变量

创建 `.env` 文件或设置环境变量：

```bash
SERVER_PORT=8080
MYSQL_HOST=localhost
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=password
MYSQL_DATABASE=cloud_storage
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=files
MINIO_USE_SSL=false
CHUNK_SIZE=10485760  # 10MB
MAX_FILE_SIZE=10737418240  # 10GB
```

### 4. 启动MinIO（使用Docker）

```bash
docker run -d \
  -p 9000:9000 \
  -p 9001:9001 \
  --name minio \
  -e "MINIO_ROOT_USER=minioadmin" \
  -e "MINIO_ROOT_PASSWORD=minioadmin" \
  minio/minio server /data --console-address ":9001"
```

### 5. 启动应用

```bash
go run cmd/server/main.go
```

应用将在 `http://localhost:8080` 启动。

## API 文档

### 文件上传

#### 1. 初始化上传

```http
POST /api/files/upload/init
Content-Type: application/json

{
  "file_name": "example.txt",
  "file_size": 10485760,
  "mime_type": "text/plain"
}
```

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "file_id": "uuid",
    "chunks": [
      {"index": 0, "size": 10485760}
    ]
  }
}
```

#### 2. 上传分块

```http
POST /api/files/upload/chunk
Content-Type: multipart/form-data

file_id: uuid
chunk_index: 0
chunk: [binary data]
```

#### 3. 完成上传

```http
POST /api/files/upload/complete
Content-Type: application/json

{
  "file_id": "uuid"
}
```

#### 4. 取消上传

```http
POST /api/files/upload/abort
Content-Type: application/json

{
  "file_id": "uuid"
}
```

### 文件管理

#### 1. 获取文件列表

```http
GET /api/files?page=1&page_size=20
```

#### 2. 获取文件详情

```http
GET /api/files/:id
```

#### 3. 下载文件

```http
GET /api/files/:id/download
```

#### 4. 删除文件

```http
DELETE /api/files/:id
```

## 测试

### 运行单元测试

```bash
go test ./tests/unit/... -v
```

### 运行性能测试

```bash
go test ./tests/benchmark/... -bench=. -benchmem
```

### 查看测试覆盖率

```bash
go test ./... -cover
```

## 部署

### 使用Docker Compose（推荐）

创建 `docker-compose.yml`：

```yaml
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: password
      MYSQL_DATABASE: cloud_storage
    ports:
      - "3306:3306"
    volumes:
      - mysql_data:/var/lib/mysql

  minio:
    image: minio/minio
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin
    ports:
      - "9000:9000"
      - "9001:9001"
    volumes:
      - minio_data:/data

volumes:
  mysql_data:
  minio_data:
```

启动服务：

```bash
docker-compose up -d
```

## 性能优化

- 分块大小：默认10MB，可根据网络环境调整
- 并行上传：支持多个分块同时上传
- 流式下载：避免将整个文件加载到内存
- 连接池：数据库和对象存储使用连接池

## 注意事项

1. 确保MySQL和MinIO服务已启动
2. 确保MinIO存储桶已创建（应用会自动创建）
3. 大文件上传建议使用分块上传
4. 生产环境请修改默认密码和密钥

## 许可证

MIT License

