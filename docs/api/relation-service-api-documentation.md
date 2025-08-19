# 关系服务 (Relation Service) API 文档

## 创建日期
2024-12-24

## 创建目的
本文档记录了关系服务 (Relation Service) 的所有API接口，包括关注管理和黑名单管理功能，为前端开发和其他服务集成提供参考。

## 服务概述
关系服务负责管理用户之间的关系，包括关注/粉丝关系和黑名单机制，是平台社交功能的核心服务之一。

## API基础路径
所有API接口的基础路径为: `/api/v1`

## 认证说明
除健康检查接口外，所有API接口均需要JWT认证。认证通过后，用户ID会被存储在请求上下文中。

## 实现的API接口列表

### 1. 健康检查接口

#### GET /health
- **功能**: 检查服务健康状态
- **认证**: 不需要
- **参数**: 无
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": {
      "message": "Service is healthy"
    }
  }
  ```

### 2. 关注管理接口

#### POST /follows/:id
- **功能**: 关注用户
- **认证**: 需要
- **参数**: 
  - `id`: 被关注用户的ID (路径参数)
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": {
      "message": "关注成功"
    }
  }
  ```

#### DELETE /follows/:id
- **功能**: 取消关注用户
- **认证**: 需要
- **参数**: 
  - `id`: 被取消关注用户的ID (路径参数)
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": {
      "message": "取消关注成功"
    }
  }
  ```

#### GET /follows/my
- **功能**: 获取当前用户的关注列表
- **认证**: 需要
- **参数**: 无
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": [
      {
        "id": 1,
        "user_id": 2,
        "name": "张三",
        "avatar": "https://example.com/avatar.jpg",
        "created_at": "2024-12-20T10:30:00Z"
      },
      // 更多关注用户...
    ]
  }
  ```

#### GET /follows/followers/my
- **功能**: 获取当前用户的粉丝列表
- **认证**: 需要
- **参数**: 无
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": [
      {
        "id": 3,
        "user_id": 4,
        "name": "李四",
        "avatar": "https://example.com/avatar2.jpg",
        "created_at": "2024-12-21T15:45:00Z"
      },
      // 更多粉丝...
    ]
  }
  ```

#### GET /follows/check/:id
- **功能**: 检查当前用户是否关注了指定用户
- **认证**: 需要
- **参数**: 
  - `id`: 被检查用户的ID (路径参数)
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": {
      "is_following": true
    }
  }
  ```

#### GET /follows/mutual/:id
- **功能**: 检查当前用户与指定用户是否互相关注
- **认证**: 需要
- **参数**: 
  - `id`: 被检查用户的ID (路径参数)
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": {
      "is_mutual": true
    }
  }
  ```

### 3. 黑名单管理接口

#### POST /blacklists/:id
- **功能**: 将指定用户添加到黑名单
- **认证**: 需要
- **参数**: 
  - `id`: 被添加用户的ID (路径参数)
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": {
      "message": "添加到黑名单成功"
    }
  }
  ```

#### DELETE /blacklists/:id
- **功能**: 将指定用户从黑名单中移除
- **认证**: 需要
- **参数**: 
  - `id`: 被移除用户的ID (路径参数)
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": {
      "message": "从黑名单移除成功"
    }
  }
  ```

#### GET /blacklists/my
- **功能**: 获取当前用户的黑名单列表
- **认证**: 需要
- **参数**: 无
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": [
      {
        "id": 5,
        "user_id": 6,
        "name": "王五",
        "avatar": "https://example.com/avatar3.jpg",
        "created_at": "2024-12-22T09:15:00Z"
      },
      // 更多黑名单用户...
    ]
  }
  ```

#### GET /blacklists/check/:id
- **功能**: 检查指定用户是否在当前用户的黑名单中
- **认证**: 需要
- **参数**: 
  - `id`: 被检查用户的ID (路径参数)
- **响应示例**: 
  ```json
  {
    "status": "success",
    "data": {
      "is_blocked": true
    }
  }
  ```

## 数据类型定义

### 标准响应格式
```typescript
interface StandardResponse {
  status: 'success' | 'error';
  data: any;
  message?: string;
  error?: string;
}
```

### 用户关系项
```typescript
interface RelationItem {
  id: number;
  user_id: number;
  name: string;
  avatar: string;
  created_at: string;
}
```

## 错误码说明
| 错误码 | 描述 |
|-------|------|
| 400 | 请求参数错误 |
| 401 | 未授权访问 |
| 500 | 服务器内部错误 |

## 使用示例
```typescript
// 关注用户示例
import { request } from '@/utils/request'

async function followUser(userId: number) {
  try {
    const response = await request({
      url: `/api/v1/follows/${userId}`,
      method: 'post'
    })
    console.log('关注成功:', response.data)
    return response.data
  } catch (error) {
    console.error('关注失败:', error)
    throw error
  }
}
```

## 后续建议
1. 添加分页功能以支持大量关注/粉丝/黑名单数据的获取
2. 实现批量操作API，提高管理效率
3. 添加关注推荐功能
4. 完善权限控制，确保用户只能操作自己的关系数据
5. 考虑添加关系数据缓存，提高查询性能

## 文档版本
1.0.0