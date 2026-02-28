# CloudLink API 文档

## 概述

CloudLink 是一个轻量级的多云存储聚合服务，提供统一的 RESTful API 接口来管理和访问多个云存储服务。

- **版本**: 0.1.0
- **基础 URL**: `http://localhost:5247`
- **协议**: HTTP/HTTPS
- **数据格式**: JSON

## 认证方式

CloudLink 使用 API Token 进行认证。所有 API 请求都需要在 HTTP Header 中携带 Token。

### 认证 Header

```
X-API-Token: your-api-token-here
```

### 配置 API Token

在启动服务前，通过环境变量设置 API Token：

```bash
export API_TOKEN=your-secret-token-here
# 或在 .env 文件中配置
echo "API_TOKEN=your-secret-token-here" >> .env
```

### 示例请求

```bash
curl -H "X-API-Token: your-api-token-here" \
  http://localhost:5247/api/v1/accounts
```

## 支持的云存储 Provider

CloudLink 支持以下 7 个主流网盘服务：

| Provider 类型 | 名称 | 认证方式 |
|--------------|------|---------|
| `aliyun` | 阿里云盘 | refresh_token |
| `baidu` | 百度网盘 | access_token, refresh_token |
| `quark` | 夸克网盘 | cookie |
| `p115` | 115 网盘 | cookie |
| `tianyi` | 天翼云盘 | access_token, refresh_token |
| `pan123` | 123 云盘 | access_token |
| `lanzou` | 蓝奕云 | cookie |

### 各 Provider 认证凭据说明

#### 阿里云盘 (aliyun)

```json
{
  "refresh_token": "your_refresh_token"
}
```

获取方式：
1. 登录阿里云盘网页版
2. 打开浏览器开发者工具 (F12)
3. 在 Application/Storage > Local Storage 中查找 `token` 相关字段

#### 百度网盘 (baidu)

```json
{
  "access_token": "your_access_token",
  "refresh_token": "your_refresh_token"
}
```

获取方式：
1. 登录百度网盘网页版
2. 打开浏览器开发者工具 (F12)
3. 在 Network 标签中查看请求 Header 中的 token 信息

#### 夸克网盘 (quark)

```json
{
  "cookie": "your_cookie_string"
}
```

获取方式：
1. 登录夸克网盘网页版
2. 打开浏览器开发者工具 (F12)
3. 在 Application/Storage > Cookies 中复制完整 Cookie 字符串

#### 115 网盘 (p115)

```json
{
  "cookie": "your_cookie_string"
}
```

获取方式：同夸克网盘

#### 天翼云盘 (tianyi)

```json
{
  "access_token": "your_access_token",
  "refresh_token": "your_refresh_token"
}
```

获取方式：同百度网盘

#### 123 云盘 (pan123)

```json
{
  "access_token": "your_access_token"
}
```

获取方式：
1. 登录 123 云盘网页版
2. 打开浏览器开发者工具 (F12)
3. 在 Network 标签中查看请求 Header 中的 Authorization 字段

#### 蓝奕云 (lanzou)

```json
{
  "cookie": "your_cookie_string"
}
```

获取方式：同夸克网盘

## API 端点列表

### 健康检查

#### GET /health

检查服务健康状态。

**请求示例**:

```bash
curl http://localhost:5247/health
```

**响应示例**:

```json
{
  "status": "ok",
  "service": "CloudLink"
}
```

### 版本信息

#### GET /api/v1/version

获取服务版本信息。

**请求示例**:

```bash
curl http://localhost:5247/api/v1/version
```

**响应示例**:

```json
{
  "version": "0.1.0",
  "service": "CloudLink"
}
```

---

## 帐号管理 API

### 1. 添加网盘帐号

**端点**: `POST /api/v1/accounts`

**描述**: 添加一个新的网盘帐号。

**请求 Body**:

```json
{
  "provider_type": "aliyun",
  "name": "我的阿里云盘",
  "credentials": {
    "refresh_token": "your_refresh_token_here"
  }
}
```

**请求示例**:

```bash
curl -X POST http://localhost:5247/api/v1/accounts \
  -H "X-API-Token: your-api-token" \
  -H "Content-Type: application/json" \
  -d '{
    "provider_type": "aliyun",
    "name": "我的阿里云盘",
    "credentials": {
      "refresh_token": "your_refresh_token"
    }
  }'
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "provider_type": "aliyun",
    "name": "我的阿里云盘",
    "status": "active",
    "created_at": "2026-03-01T00:00:00Z",
    "updated_at": "2026-03-01T00:00:00Z"
  }
}
```

### 2. 查看帐号列表

**端点**: `GET /api/v1/accounts`

**描述**: 获取所有网盘帐号列表（凭据已脱敏）。

**请求示例**:

```bash
curl -H "X-API-Token: your-api-token" \
  http://localhost:5247/api/v1/accounts
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 1,
      "provider_type": "aliyun",
      "name": "我的阿里云盘",
      "status": "active",
      "created_at": "2026-03-01T00:00:00Z",
      "updated_at": "2026-03-01T00:00:00Z"
    },
    {
      "id": 2,
      "provider_type": "baidu",
      "name": "我的百度网盘",
      "status": "active",
      "created_at": "2026-03-01T00:00:00Z",
      "updated_at": "2026-03-01T00:00:00Z"
    }
  ]
}
```

### 3. 查看单个帐号详情

**端点**: `GET /api/v1/accounts/{id}`

**描述**: 根据 ID 获取单个帐号的详细信息（凭据已脱敏）。

**路径参数**:
- `id` (integer, required): 帐号 ID

**请求示例**:

```bash
curl -H "X-API-Token: your-api-token" \
  http://localhost:5247/api/v1/accounts/1
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "provider_type": "aliyun",
    "name": "我的阿里云盘",
    "status": "active",
    "created_at": "2026-03-01T00:00:00Z",
    "updated_at": "2026-03-01T00:00:00Z"
  }
}
```

### 4. 更新帐号信息

**端点**: `PUT /api/v1/accounts/{id}`

**描述**: 更新指定帐号的名称、凭据或状态。

**路径参数**:
- `id` (integer, required): 帐号 ID

**请求 Body**:

```json
{
  "name": "新的帐号名称",
  "credentials": {
    "refresh_token": "new_refresh_token"
  },
  "status": "inactive"
}
```

**请求示例**:

```bash
curl -X PUT http://localhost:5247/api/v1/accounts/1 \
  -H "X-API-Token: your-api-token" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "更新后的阿里云盘"
  }'
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "provider_type": "aliyun",
    "name": "更新后的阿里云盘",
    "status": "active",
    "created_at": "2026-03-01T00:00:00Z",
    "updated_at": "2026-03-01T00:10:00Z"
  }
}
```

### 5. 删除帐号

**端点**: `DELETE /api/v1/accounts/{id}`

**描述**: 根据 ID 删除指定的网盘帐号。

**路径参数**:
- `id` (integer, required): 帐号 ID

**请求示例**:

```bash
curl -X DELETE http://localhost:5247/api/v1/accounts/1 \
  -H "X-API-Token: your-api-token"
```

**响应示例**:

```json
{
  "code": 200,
  "message": "帐号删除成功"
}
```

### 6. 测试帐号连接

**端点**: `POST /api/v1/accounts/{id}/test`

**描述**: 测试指定帐号的网盘连接是否正常。

**路径参数**:
- `id` (integer, required): 帐号 ID

**请求示例**:

```bash
curl -X POST http://localhost:5247/api/v1/accounts/1/test \
  -H "X-API-Token: your-api-token"
```

**响应示例**:

```json
{
  "code": 200,
  "message": "连接测试成功",
  "data": {
    "status": "ok",
    "provider": "aliyun"
  }
}
```

---

## Provider API

### 获取支持的 Provider 列表

**端点**: `GET /api/v1/providers`

**描述**: 获取所有支持的云存储 Provider 及其认证方式。

**请求示例**:

```bash
curl -H "X-API-Token: your-api-token" \
  http://localhost:5247/api/v1/providers
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "name": "aliyun",
      "type": "aliyun",
      "display_name": "阿里云盘",
      "icon": "https://example.com/aliyun.png",
      "auth_methods": [
        {
          "type": "refresh_token",
          "fields": [
            {
              "name": "refresh_token",
              "label": "Refresh Token",
              "type": "text",
              "required": true
            }
          ]
        }
      ],
      "description": "阿里云盘存储服务"
    }
  ]
}
```

---

## 分享管理 API

### 1. 创建分享链接

**端点**: `POST /api/v1/shares`

**描述**: 为指定帐号的文件创建分享链接。

**请求 Body**:

```json
{
  "account_id": 1,
  "file_ids": ["file_id_1", "file_id_2"],
  "password": "1234",
  "expire_days": 7,
  "description": "分享给朋友",
  "disable_preview": false,
  "disable_save": false,
  "disable_download": false
}
```

**字段说明**:
- `account_id` (integer, required): 帐号 ID
- `file_ids` (array, required): 文件 ID 列表
- `password` (string, optional): 分享密码
- `expire_days` (integer, optional): 过期天数
- `description` (string, optional): 分享描述
- `disable_preview` (boolean, optional): 禁止预览
- `disable_save` (boolean, optional): 禁止保存
- `disable_download` (boolean, optional): 禁止下载

**请求示例**:

```bash
curl -X POST http://localhost:5247/api/v1/shares \
  -H "X-API-Token: your-api-token" \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 1,
    "file_ids": ["file123", "file456"],
    "password": "1234",
    "expire_days": 7
  }'
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "account_id": 1,
    "provider_type": "aliyun",
    "file_ids": "file123,file456",
    "share_url": "https://www.aliyundrive.com/s/abc123",
    "share_pwd": "1234",
    "expiration": "2026-03-08T00:00:00Z",
    "created_at": "2026-03-01T00:00:00Z"
  }
}
```

### 2. 查看分享历史记录

**端点**: `GET /api/v1/shares`

**描述**: 获取分享历史记录列表，支持分页和筛选。

**查询参数**:
- `page` (integer, optional): 页码，默认 1
- `page_size` (integer, optional): 每页数量，默认 20
- `provider_type` (string, optional): Provider 类型筛选
- `account_id` (integer, optional): 帐号 ID 筛选

**请求示例**:

```bash
curl -H "X-API-Token: your-api-token" \
  "http://localhost:5247/api/v1/shares?page=1&page_size=20&provider_type=aliyun"
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 1,
        "account_id": 1,
        "provider_type": "aliyun",
        "file_ids": "file123,file456",
        "share_url": "https://www.aliyundrive.com/s/abc123",
        "share_pwd": "1234",
        "expiration": "2026-03-08T00:00:00Z",
        "created_at": "2026-03-01T00:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20
  }
}
```

### 3. 获取单条分享详情

**端点**: `GET /api/v1/shares/{id}`

**描述**: 根据 ID 获取单条分享记录的详细信息。

**路径参数**:
- `id` (integer, required): 分享 ID

**请求示例**:

```bash
curl -H "X-API-Token: your-api-token" \
  http://localhost:5247/api/v1/shares/1
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "account_id": 1,
    "provider_type": "aliyun",
    "file_ids": "file123,file456",
    "share_url": "https://www.aliyundrive.com/s/abc123",
    "share_pwd": "1234",
    "expiration": "2026-03-08T00:00:00Z",
    "created_at": "2026-03-01T00:00:00Z"
  }
}
```

---

## 扫码登录 API

部分 Provider 支持扫码登录方式，无需手动获取 Token。

### 1. 发起扫码登录

**端点**: `POST /api/v1/accounts/qr/start`

**描述**: 发起扫码登录请求，返回二维码图片和会话 ID。

**请求 Body**:

```json
{
  "provider_type": "aliyun"
}
```

**请求示例**:

```bash
curl -X POST http://localhost:5247/api/v1/accounts/qr/start \
  -H "X-API-Token: your-api-token" \
  -H "Content-Type: application/json" \
  -d '{
    "provider_type": "aliyun"
  }'
```

**响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "session_id": "550e8400-e29b-41d4-a716-446655440000",
    "qr_code": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAA...",
    "expires_at": "2026-03-01T00:05:00Z"
  }
}
```

### 2. 轮询扫码状态

**端点**: `GET /api/v1/accounts/qr/status/{session_id}`

**描述**: 通过 SSE (Server-Sent Events) 流实时推送扫码登录状态更新。

**路径参数**:
- `session_id` (string, required): 会话 ID

**请求示例**:

```bash
curl -H "X-API-Token: your-api-token" \
  http://localhost:5247/api/v1/accounts/qr/status/550e8400-e29b-41d4-a716-446655440000
```

**SSE 事件流示例**:

```
event: waiting
data: {"status":"waiting","message":"等待扫码"}

event: scanned
data: {"status":"scanned","message":"已扫码，等待确认"}

event: success
data: {"status":"success","message":"登录成功","credentials":{"refresh_token":"xxx"}}
```

**事件类型**:
- `waiting`: 等待扫码
- `scanned`: 已扫码，等待确认
- `success`: 登录成功
- `expired`: 二维码已过期
- `error`: 发生错误

---

## 错误响应

所有 API 在发生错误时返回统一格式的错误响应。

**错误响应格式**:

```json
{
  "code": 400,
  "message": "错误描述信息"
}
```

**常见错误码**:

| 状态码 | 说明 |
|-------|------|
| 400 | 请求参数错误 |
| 401 | 未授权（缺少或无效的 API Token）|
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

---

## 完整示例：添加阿里云盘帐号并创建分享

### 步骤 1: 添加帐号

```bash
curl -X POST http://localhost:5247/api/v1/accounts \
  -H "X-API-Token: your-api-token" \
  -H "Content-Type: application/json" \
  -d '{
    "provider_type": "aliyun",
    "name": "我的阿里云盘",
    "credentials": {
      "refresh_token": "your_refresh_token"
    }
  }'
```

响应获得 `account_id: 1`

### 步骤 2: 测试连接

```bash
curl -X POST http://localhost:5247/api/v1/accounts/1/test \
  -H "X-API-Token: your-api-token"
```

### 步骤 3: 创建分享链接

```bash
curl -X POST http://localhost:5247/api/v1/shares \
  -H "X-API-Token: your-api-token" \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 1,
    "file_ids": ["file123"],
    "password": "1234",
    "expire_days": 7
  }'
```

### 步骤 4: 查看分享历史

```bash
curl -H "X-API-Token: your-api-token" \
  http://localhost:5247/api/v1/shares
```

---

## Swagger UI

访问交互式 API 文档：

```
http://localhost:5247/swagger/index.html
```

Swagger UI 提供可视化的 API 浏览和测试功能。

---

## 技术支持

- **GitHub**: https://github.com/OpenListTeam/CloudLink
- **Issues**: https://github.com/OpenListTeam/CloudLink/issues
- **License**: AGPL-3.0
