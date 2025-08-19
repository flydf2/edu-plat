# 文件服务URL生成功能实现文档

## 变更概述

本次更新为文件服务(file-service)添加了文件上传后返回可访问URL的功能，使用户能够直接通过HTTP访问上传的文件。

## 主要变更内容

### 1. 配置更新

**文件**: `configs/config.yaml`
- 新增 `server.domain` 配置项，用于指定文件服务的域名
- 默认值: `http://localhost:8088`

### 2. 数据结构更新

**新增文件**: `internal/dto/response/file_response.go`
- `FileUploadResponse`: 文件上传响应结构，包含可访问的URL
- `FileListResponse`: 文件列表响应结构
- `BatchUploadResponse`: 批量上传响应结构

### 3. 服务层更新

**文件**: `internal/service/file_service.go`
- 新增 `domain` 字段到 `fileService` 结构体
- 新增 `GenerateFileURL` 方法，用于根据文件路径生成可访问的URL
- 更新 `NewFileService` 构造函数，接受域名参数

### 4. 处理器层更新

**文件**: `internal/handler/file_handler.go`
- 更新 `UploadFile` 方法，返回包含URL的响应
- 更新 `BatchUploadFiles` 方法，返回包含URL的批量上传响应
- 更新 `GetFileByID` 方法，返回包含URL的文件信息
- 更新 `GetUserFiles` 方法，返回包含URL的文件列表

### 5. 配置结构更新

**文件**: `internal/config/config.go`
- 在 `ServerConfig` 结构体中添加 `Domain` 字段

### 6. 启动文件更新

**文件**: `cmd/http/main.go`
- 更新文件服务初始化，传递域名配置

## URL生成规则

生成的文件URL遵循以下格式：
```
{domain}/{relative_path}
```

其中：
- `domain`: 配置文件中指定的服务器域名
- `relative_path`: 相对于存储目录的文件路径

## API响应示例

### 单文件上传响应
```json
{
  "id": 1,
  "user_id": 1,
  "file_name": "example.jpg",
  "file_url": "http://localhost:8088/uploads/123e4567-e89b-12d3-a456-426614174000.jpg",
  "file_size": 102400,
  "file_type": "image/jpeg",
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

### 批量上传响应
```json
{
  "success_count": 2,
  "failed_count": 0,
  "files": [
    {
      "id": 1,
      "user_id": 1,
      "file_name": "example1.jpg",
      "file_url": "http://localhost:8088/uploads/123e4567-e89b-12d3-a456-426614174000.jpg",
      "file_size": 102400,
      "file_type": "image/jpeg",
      "created_at": "2024-01-15T10:00:00Z",
      "updated_at": "2024-01-15T10:00:00Z"
    }
  ]
}
```

### 文件列表响应
```json
{
  "files": [
    {
      "id": 1,
      "user_id": 1,
      "file_name": "example.jpg",
      "file_url": "http://localhost:8088/uploads/123e4567-e89b-12d3-a456-426614174000.jpg",
      "file_size": 102400,
      "file_type": "image/jpeg",
      "created_at": "2024-01-15T10:00:00Z",
      "updated_at": "2024-01-15T10:00:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "pageSize": 10
}
```

## 使用说明

### 配置域名

在生产环境中，需要将配置文件中的 `server.domain` 修改为实际的服务器域名，例如：

```yaml
server:
  mode: debug
  http_port: 8088
  port: 8088
  domain: https://files.yourdomain.com
```

### 访问文件

上传文件后，API响应中的 `file_url` 字段即为可直接访问的URL。用户可以通过浏览器或HTTP客户端直接访问该URL下载文件。

## 兼容性说明

本次更新保持了向后兼容性，所有现有的API端点和功能继续正常工作。新增的URL字段为响应数据提供了额外的便利，不会影响现有客户端的使用。

## 后续扩展

1. **CDN支持**: 可以轻松修改为支持CDN域名
2. **路径映射**: 支持更复杂的路径映射规则
3. **访问控制**: 可以添加基于URL的访问控制机制
4. **过期URL**: 支持生成带过期时间的临时URL