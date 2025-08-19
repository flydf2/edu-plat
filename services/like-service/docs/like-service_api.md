# Like Service API 文档

## 服务信息
- **服务名称**: Like Service
- **服务端口**: 8092
- **基础URL**: http://localhost:8092

## 认证信息
- 除健康检查接口外，所有接口需要JWT认证
- 认证方式: 在请求头中添加 `Authorization: Bearer {token}`

## API端点

### 健康检查

#### GET /health
- **描述**: 检查服务是否正常运行
- **权限**: 无需认证
- **响应示例**:
```json
{
  "status": "UP",
  "like": "like service is running normally"
}
```

#### GET /api/v1/like/health
- **描述**: 检查服务是否正常运行（课程服务调用）
- **权限**: 无需认证
- **响应示例**:
```json
{
  "status": "UP",
  "like": "like service is running normally"
}
```

### 点赞管理

#### POST /api/v1/likes
- **描述**: 对目标进行点赞
- **权限**: 需要认证
- **请求体**:
```json
{
  "target_id": 1,          // 目标ID (必填)
  "target_type": "article" // 目标类型: comment, article, course (必填)
}
```
- **响应示例** (成功):
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "success": true
  }
}
```
- **响应示例** (已点赞):
```json
{
  "code": 400,
  "message": "已经点赞过",
  "data": {
    "error": "already liked"
  }
}
```

#### DELETE /api/v1/likes
- **描述**: 取消点赞
- **权限**: 需要认证
- **请求体**:
```json
{
  "target_id": 1,          // 目标ID (必填)
  "target_type": "article" // 目标类型: comment, article, course (必填)
}
```
- **响应示例** (成功):
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "success": true
  }
}
```

#### GET /api/v1/likes/check
- **描述**: 检查用户是否已点赞目标
- **权限**: 需要认证
- **请求参数**:
  - target_id: 目标ID (必填)
  - target_type: 目标类型 (必填)
- **响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "is_liked": true
  }
}
```

#### GET /api/v1/likes/count
- **描述**: 获取目标的点赞数量
- **权限**: 需要认证
- **请求参数**:
  - target_id: 目标ID (必填)
  - target_type: 目标类型 (必填)
- **响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "count": 10
  }
}
```

#### GET /api/v1/likes/user
- **描述**: 获取用户的点赞列表
- **权限**: 需要认证
- **请求参数** (可选):
  - target_type: 目标类型 (可选)
  - page: 页码 (默认1)
  - page_size: 每页数量 (默认10)
- **响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "likes": [
      {
        "id": 1,
        "target_id": 100,
        "target_type": "article",
        "created_at": "2024-12-21T10:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 10
  }
}
```