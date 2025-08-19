# 文件服务 (File Service) API 文档

## 概述
文件服务提供了文件上传、下载、查询和管理的功能，支持单点上传、批量上传和文件元数据管理。

## 基础路径
所有API端点的基础路径为：`/api/files`

## API 端点

### 1. 单点文件上传
- **URL**: `/`
- **方法**: `POST`
- **描述**: 上传单个文件
- **权限**: 已认证用户
- **请求参数**: 
  - `file`: 要上传的文件 (multipart/form-data)
- **请求示例**: 
```bash
curl -X POST -H "Authorization: Bearer {token}" -F "file=@/path/to/file.jpg" http://localhost:8080/api/files
```
- **响应参数**: 
  - `id`: 文件ID
  - `user_id`: 用户ID
  - `file_name`: 文件名
  - `file_path`: 文件路径
  - `file_size`: 文件大小 (字节)
  - `file_type`: 文件类型
  - `created_at`: 创建时间
  - `updated_at`: 更新时间
- **响应示例**: 
```json
{
  "id": 1,
  "user_id": 123,
  "file_name": "example.jpg",
  "file_path": "/storage/123e4567-e89b-12d3-a456-426614174000.jpg",
  "file_size": 102400,
  "file_type": "image/jpeg",
  "created_at": "2023-11-15T10:00:00Z",
  "updated_at": "2023-11-15T10:00:00Z"
}
```
- **状态码**: 
  - 201: 创建成功
  - 400: 请求参数错误
  - 401: 未认证
  - 500: 服务器内部错误

### 2. 批量文件上传
- **URL**: `/batch`
- **方法**: `POST`
- **描述**: 批量上传多个文件
- **权限**: 已认证用户
- **请求参数**: 
  - `files`: 要上传的文件列表 (multipart/form-data)
- **请求示例**: 
```bash
curl -X POST -H "Authorization: Bearer {token}" -F "files[]=@/path/to/file1.jpg" -F "files[]=@/path/to/file2.txt" http://localhost:8080/api/files/batch
```
- **响应参数**: 文件对象数组，每个对象结构同单点上传
- **响应示例**: 
```json
[
  {
    "id": 1,
    "user_id": 123,
    "file_name": "file1.jpg",
    "file_path": "/storage/123e4567-e89b-12d3-a456-426614174000.jpg",
    "file_size": 102400,
    "file_type": "image/jpeg",
    "created_at": "2023-11-15T10:00:00Z",
    "updated_at": "2023-11-15T10:00:00Z"
  },
  {
    "id": 2,
    "user_id": 123,
    "file_name": "file2.txt",
    "file_path": "/storage/234e5678-e9ab-23d4-b567-537725285111.txt",
    "file_size": 2048,
    "file_type": "text/plain",
    "created_at": "2023-11-15T10:00:01Z",
    "updated_at": "2023-11-15T10:00:01Z"
  }
]
```
- **状态码**: 
  - 201: 创建成功
  - 400: 请求参数错误
  - 401: 未认证
  - 500: 服务器内部错误

### 3. 获取文件信息
- **URL**: `/{id}`
- **方法**: `GET`
- **描述**: 根据文件ID获取文件信息
- **权限**: 已认证用户（只能获取自己的文件）
- **请求参数**: 
  - `id`: 文件ID (路径参数)
- **请求示例**: 
```bash
curl -X GET -H "Authorization: Bearer {token}" http://localhost:8080/api/files/1
```
- **响应参数**: 同单点上传响应
- **状态码**: 
  - 200: 成功
  - 401: 未认证
  - 404: 文件不存在
  - 500: 服务器内部错误

### 4. 获取用户文件列表
- **URL**: `/`
- **方法**: `GET`
- **描述**: 获取当前用户的文件列表
- **权限**: 已认证用户
- **请求参数**: 
  - `page`: 页码 (默认: 1)
  - `pageSize`: 每页数量 (默认: 10)
- **请求示例**: 
```bash
curl -X GET -H "Authorization: Bearer {token}" http://localhost:8080/api/files?page=1&pageSize=10
```
- **响应参数**: 
  - `files`: 文件对象数组
  - `total`: 总文件数
  - `page`: 当前页码
  - `pageSize`: 每页数量
- **响应示例**: 
```json
{
  "files": [
    {
      "id": 1,
      "user_id": 123,
      "file_name": "example.jpg",
      "file_path": "/storage/123e4567-e89b-12d3-a456-426614174000.jpg",
      "file_size": 102400,
      "file_type": "image/jpeg",
      "created_at": "2023-11-15T10:00:00Z",
      "updated_at": "2023-11-15T10:00:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "pageSize": 10
}
```
- **状态码**: 
  - 200: 成功
  - 401: 未认证
  - 500: 服务器内部错误

### 5. 更新文件信息
- **URL**: `/{id}`
- **方法**: `PUT`
- **描述**: 更新文件信息（目前仅支持更新文件名）
- **权限**: 已认证用户（只能更新自己的文件）
- **请求参数**: 
  - `id`: 文件ID (路径参数)
  - `file_name`: 新文件名 (请求体)
- **请求示例**: 
```bash
curl -X PUT -H "Authorization: Bearer {token}" -H "Content-Type: application/json" -d '{"file_name": "new-name.jpg"}' http://localhost:8080/api/files/1
```
- **响应参数**: 更新后的文件对象
- **状态码**: 
  - 200: 成功
  - 400: 请求参数错误
  - 401: 未认证
  - 404: 文件不存在
  - 500: 服务器内部错误

### 6. 删除文件
- **URL**: `/{id}`
- **方法**: `DELETE`
- **描述**: 删除文件
- **权限**: 已认证用户（只能删除自己的文件）
- **请求参数**: 
  - `id`: 文件ID (路径参数)
- **请求示例**: 
```bash
curl -X DELETE -H "Authorization: Bearer {token}" http://localhost:8080/api/files/1
```
- **响应参数**: 无
- **状态码**: 
  - 204: 成功
  - 401: 未认证
  - 404: 文件不存在
  - 500: 服务器内部错误

## 缺失功能
目前文件服务缺少以下功能，计划后续实现：
1. 文件下载API
2. 文件分片上传API
3. 文件预览API
4. 支持云存储（如AWS S3、阿里云OSS等）