# 收藏服务 API 文档

## 概述

收藏服务提供了用户收藏内容的功能，支持创建收藏、取消收藏、检查收藏状态、获取收藏列表和获取收藏数量等操作。

## API 列表

### 1. 创建收藏

**URL**: `/api/v1/collects`
**方法**: `POST`
**认证**: 需要 JWT 认证
**请求体**:
```json
{
  "content_id": 1,
  "content_type": "course"
}
```
**参数说明**:
- `content_id`: 内容 ID (必填)
- `content_type`: 内容类型 (必填，可选值: `course`, `article`, `video`)

**响应**:
```json
{
  "code": 201,
  "collect": "success",
  "data": {
    "collect": "收藏成功"
  }
}
```

### 2. 取消收藏

**URL**: `/api/v1/collects/{content_type}/{content_id}`
**方法**: `DELETE`
**认证**: 需要 JWT 认证
**路径参数**:
- `content_type`: 内容类型
- `content_id`: 内容 ID

**响应**:
```json
{
  "code": 200,
  "collect": "success",
  "data": {
    "collect": "取消收藏成功"
  }
}
```

### 3. 检查收藏状态

**URL**: `/api/v1/collects/status/{content_type}/{content_id}`
**方法**: `GET`
**认证**: 需要 JWT 认证
**路径参数**:
- `content_type`: 内容类型
- `content_id`: 内容 ID

**响应**:
```json
{
  "code": 200,
  "collect": "success",
  "data": {
    "is_collected": true
  }
}
```

### 4. 获取收藏列表

**URL**: `/api/v1/collects`
**方法**: `GET`
**认证**: 需要 JWT 认证
**查询参数**:
- `content_type`: 内容类型 (可选)
- `page`: 页码 (默认: 1)
- `page_size`: 每页数量 (默认: 20)

**响应**:
```json
{
  "code": 200,
  "collect": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "user_id": 1001,
        "content_id": 1,
        "content_type": "course",
        "created_at": "2024-12-21T10:00:00Z",
        "updated_at": "2024-12-21T10:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 20
  }
}
```

### 5. 获取收藏数量

**URL**: `/api/v1/collects/count`
**方法**: `GET`
**认证**: 需要 JWT 认证
**查询参数**:
- `content_type`: 内容类型 (可选)

**响应**:
```json
{
  "code": 200,
  "collect": "success",
  "data": {
    "count": 5
  }
}
```

## 错误码说明

| 错误码 | 描述 |
|--------|------|
| 400    | 请求参数错误 |
| 401    | 未授权访问 |
| 500    | 服务器内部错误 |