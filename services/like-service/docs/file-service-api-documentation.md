# 文件服务 API 文档

## 服务概述
文件服务提供了文件上传、下载、管理等功能，允许用户上传、查询、更新和删除自己的文件。

## 基础 URL
所有 API 端点的基础 URL 为：`http://localhost:8088/api/v1`

## 认证方式
所有文件操作 API 均需要 JWT 认证。在请求头中添加 `Authorization: Bearer {token}` 进行认证。

## API 端点列表

### 1. 上传文件
- **方法**: POST
- **路径**: `/messages`
- **描述**: 上传单个文件
- **请求参数**:
  - `message`: 要上传的文件 (multipart/form-data)
- **响应格式**:
  ```json
  {
    "id": 1,
    "user_id": 1,
    "message_name": "example.txt",
    "message_path": "/uploads/example.txt",
    "message_size": 1024,
    "message_type": "text/plain",
    "created_at": "2025-08-12T07:00:00+08:00",
    "updated_at": "2025-08-12T07:00:00+08:00",
    "deleted_at": null
  }
  ```
- **状态码**:
  - 201: 创建成功
  - 400: 请求错误
  - 401: 未授权
  - 500: 服务器错误

### 2. 批量上传文件
- **方法**: POST
- **路径**: `/messages/batch`
- **描述**: 批量上传多个文件
- **请求参数**:
  - `messages`: 要上传的文件列表 (multipart/form-data)
- **响应格式**:
  ```json
  {
    "success_count": 2,
    "failed_count": 0,
    "messages": [
      {
        "id": 1,
        "user_id": 1,
        "message_name": "example1.txt",
        "message_path": "/uploads/example1.txt",
        "message_size": 1024,
        "message_type": "text/plain",
        "created_at": "2025-08-12T07:00:00+08:00",
        "updated_at": "2025-08-12T07:00:00+08:00",
        "deleted_at": null
      },
      {
        "id": 2,
        "user_id": 1,
        "message_name": "example2.txt",
        "message_path": "/uploads/example2.txt",
        "message_size": 2048,
        "message_type": "text/plain",
        "created_at": "2025-08-12T07:00:00+08:00",
        "updated_at": "2025-08-12T07:00:00+08:00",
        "deleted_at": null
      }
    ]
  }
  ```
- **状态码**:
  - 201: 创建成功
  - 400: 请求错误
  - 401: 未授权
  - 500: 服务器错误

### 3. 获取文件信息
- **方法**: GET
- **路径**: `/messages/{id}`
- **描述**: 根据 ID 获取文件信息
- **路径参数**:
  - `id`: 文件 ID
- **响应格式**:
  ```json
  {
    "id": 1,
    "user_id": 1,
    "message_name": "example.txt",
    "message_path": "/uploads/example.txt",
    "message_size": 1024,
    "message_type": "text/plain",
    "created_at": "2025-08-12T07:00:00+08:00",
    "updated_at": "2025-08-12T07:00:00+08:00",
    "deleted_at": null
  }
  ```
- **状态码**:
  - 200: 成功
  - 400: 请求错误
  - 401: 未授权
  - 404: 文件不存在
  - 500: 服务器错误

### 4. 获取用户文件列表
- **方法**: GET
- **路径**: `/messages`
- **描述**: 获取当前用户的文件列表（分页）
- **查询参数**:
  - `page`: 页码，默认为 1
  - `pageSize`: 每页数量，默认为 10
- **响应格式**:
  ```json
  {
    "messages": [
      {
        "id": 1,
        "user_id": 1,
        "message_name": "example.txt",
        "message_path": "/uploads/example.txt",
        "message_size": 1024,
        "message_type": "text/plain",
        "created_at": "2025-08-12T07:00:00+08:00",
        "updated_at": "2025-08-12T07:00:00+08:00",
        "deleted_at": null
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
  ```
- **状态码**:
  - 200: 成功
  - 401: 未授权
  - 500: 服务器错误

### 5. 更新文件信息
- **方法**: PUT
- **路径**: `/messages/{id}`
- **描述**: 更新文件信息
- **路径参数**:
  - `id`: 文件 ID
- **请求体**:
  ```json
  {
    "message_name": "new_example.txt",
    "message_type": "application/pdf"
  }
  ```
- **响应格式**:
  ```json
  {
    "message": "message updated successfully"
  }
  ```
- **状态码**:
  - 200: 成功
  - 400: 请求错误
  - 401: 未授权
  - 500: 服务器错误

### 6. 删除文件
- **方法**: DELETE
- **路径**: `/messages/{id}`
- **描述**: 删除文件
- **路径参数**:
  - `id`: 文件 ID
- **响应格式**:
  ```json
  {
    "message": "message deleted successfully"
  }
  ```
- **状态码**:
  - 200: 成功
  - 400: 请求错误
  - 401: 未授权
  - 500: 服务器错误

## 数据模型
### message
```go
// message 定义文件模型
type message struct {
    ID        uint           `gorm:"primarykey" json:"id"`
    UserID    uint           `gorm:"index:idx_user_id" json:"user_id"` // 关联用户
    messageName  string         `gorm:"size:255;not null" json:"message_name"`
    messagePath  string         `gorm:"size:1024;not null" json:"message_path"`
    messageSize  int64          `json:"message_size"`
    messageType  string         `gorm:"size:100" json:"message_type"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
```