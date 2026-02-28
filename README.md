# CloudLink

CloudLink 是一个轻量级的多云存储聚合服务，提供统一的 API 接口来管理和访问多个云存储服务。

## 功能特性

- 🌐 **多云支持**：支持 7 个主流网盘服务
  - 阿里云盘
  - 百度网盘
  - 夸克网盘
  - 115 网盘
  - 天翼云盘
  - 123 云盘
  - 蓝奕云

- 🔐 **安全认证**：独立的 API Token 认证机制

- 📦 **单容器部署**：后端 + 嵌入式前端，开箱即用

- 💾 **轻量级存储**：默认使用 SQLite 数据库

- 🚀 **高性能**：基于 Gin Web Framework 构建

## 快速开始

### 环境要求

- Go 1.24+
- SQLite 3

### 环境变量配置

创建 `.env` 文件：

```bash
# 服务端口（默认 5247）
PORT=5247

# 数据库路径（默认 cloudlink.db）
DATABASE_PATH=cloudlink.db

# API Token（用于认证）
API_TOKEN=your-secret-token-here

# 日志级别（debug, info, warn, error）
LOG_LEVEL=info
```

### 启动服务

```bash
# 安装依赖
go mod download

# 构建
go build -o cloudlink .

# 运行
./cloudlink
```

服务将在 `http://localhost:5247` 启动。

### 验证服务

```bash
# 健康检查
curl http://localhost:5247/health

# 获取版本信息
curl http://localhost:5247/api/v1/version
```

## API 文档

API 文档通过 Swagger 提供，启动服务后访问：

```
http://localhost:5247/swagger/index.html
```

## 项目结构

```
CloudLink/
├── cmd/                    # 命令行工具
├── internal/
│   ├── model/             # 数据模型
│   ├── database/          # 数据库操作
│   ├── crypto/            # 加密工具
│   └── provider/          # 云存储 Provider 实现
├── server/
│   ├── handlers/          # HTTP 处理器
│   └── middlewares/       # 中间件
├── pkg/
│   └── httputil/          # HTTP 工具库
├── docs/                  # 文档
├── web/                   # 前端代码
├── main.go               # 入口文件
├── go.mod                # Go 模块定义
└── README.md             # 本文件
```

## 开发

### 运行测试

```bash
go test ./...
```

### 代码格式化

```bash
go fmt ./...
```

### 静态检查

```bash
go vet ./...
```

## 许可证

AGPL-3.0

## 贡献

欢迎提交 Issue 和 Pull Request！
