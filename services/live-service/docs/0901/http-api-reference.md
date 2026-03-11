# Live Service HTTP API 接口文档

## 概述
本文档描述了Live Service微服务的所有HTTP API接口，包括认证、直播间管理、观看管理、聊天管理、推流管理等功能的接口。

## 基础信息
- **服务名称**: Live Service
- **API版本**: v1, v2
- **基础路径**: `/api/v1/live`, `/api/v2/live`
- **认证方式**: JWT Token (Bearer Token)
- **响应格式**: JSON

## 通用响应格式

### 成功响应
```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

### 错误响应
```json
{
  "code": 400,
  "message": "错误信息",
  "data": null
}
```

## 认证相关

### JWT认证中间件
- **路径**: 所有需要认证的接口
- **方式**: Bearer Token
- **Header**: `Authorization: Bearer <token>`

## API v1 接口

### 1. 健康检查

#### 1.1 服务健康检查
- **路径**: `GET /health`
- **描述**: 检查服务运行状态
- **认证**: 无需认证
- **响应**:
```json
{
  "status": "ok",
  "timestamp": "2024-09-01T10:00:00Z",
  "version": "1.0.0",
  "service": "live-service"
}
```

#### 1.2 直播服务健康检查
- **路径**: `GET /api/v1/live/health`
- **描述**: 检查直播服务健康状态
- **认证**: 无需认证
- **响应**: 同上

### 2. 直播间管理

#### 2.1 创建直播间
- **路径**: `POST /api/v1/live/rooms`
- **描述**: 创建新的直播间
- **认证**: 需要JWT认证
- **请求体**:
```json
{
  "title": "直播间标题",
  "description": "直播间描述",
  "category": "分类",
  "tags": "标签1,标签2"
}
```
- **响应**: 返回创建的直播间信息

#### 2.2 获取直播间列表
- **路径**: `GET /api/v1/live/rooms`
- **描述**: 获取公开的直播间列表
- **认证**: 无需认证
- **查询参数**:
  - `page`: 页码 (默认: 1)
  - `size`: 每页大小 (默认: 20)
  - `category`: 分类筛选
  - `status`: 状态筛选 (live, paused, ended)
- **响应**: 返回直播间列表和分页信息

#### 2.3 获取所有房间列表
- **路径**: `GET /api/v1/live/rooms/all`
- **描述**: 获取所有房间列表（包括私有房间）
- **认证**: 无需认证
- **响应**: 返回所有房间列表

#### 2.4 获取直播间详情
- **路径**: `GET /api/v1/live/rooms/:roomId`
- **描述**: 获取指定直播间的详细信息
- **认证**: 无需认证
- **路径参数**:
  - `roomId`: 直播间ID
- **响应**: 返回直播间详细信息

#### 2.5 更新直播间
- **路径**: `PUT /api/v1/live/rooms/:roomId`
- **描述**: 更新直播间信息
- **认证**: 需要JWT认证（房主）
- **请求体**: 同创建直播间
- **响应**: 返回更新后的直播间信息

#### 2.6 删除直播间
- **路径**: `DELETE /api/v1/live/rooms/:roomId`
- **描述**: 删除直播间
- **认证**: 需要JWT认证（房主）
- **响应**: 成功删除确认

#### 2.7 开始直播
- **路径**: `POST /api/v1/live/rooms/:roomId/start`
- **描述**: 开始直播
- **认证**: 需要JWT认证（房主）
- **响应**: 直播开始确认

#### 2.8 停止直播
- **路径**: `POST /api/v1/live/rooms/:roomId/stop`
- **描述**: 停止直播
- **认证**: 需要JWT认证（房主）
- **响应**: 直播停止确认

#### 2.9 暂停直播
- **路径**: `POST /api/v1/live/rooms/:roomId/pause`
- **描述**: 暂停直播
- **认证**: 需要JWT认证（房主）
- **响应**: 直播暂停确认

#### 2.10 获取我的直播间
- **路径**: `GET /api/v1/live/rooms/my`
- **描述**: 获取当前用户创建的直播间
- **认证**: 需要JWT认证
- **响应**: 返回用户的直播间列表

#### 2.11 点赞直播间
- **路径**: `POST /api/v1/live/rooms/:roomId/like`
- **描述**: 给直播间点赞
- **认证**: 无需认证
- **响应**: 点赞成功确认

#### 2.12 分享直播间
- **路径**: `POST /api/v1/live/rooms/:roomId/share`
- **描述**: 分享直播间
- **认证**: 无需认证
- **响应**: 分享成功确认

#### 2.13 获取直播间统计
- **路径**: `GET /api/v1/live/rooms/:roomId/stats`
- **描述**: 获取直播间统计数据
- **认证**: 无需认证
- **响应**: 返回观看人数、点赞数等统计信息

### 3. 观看管理

#### 3.1 获取观众列表
- **路径**: `GET /api/v1/live/rooms/:roomId/viewers`
- **描述**: 获取直播间的观众列表
- **认证**: 无需认证
- **查询参数**:
  - `page`: 页码
  - `size`: 每页大小
- **响应**: 返回观众列表

#### 3.2 获取观看人数
- **路径**: `GET /api/v1/live/rooms/:roomId/viewers/count`
- **描述**: 获取直播间的观看人数
- **认证**: 无需认证
- **响应**: 返回观看人数

#### 3.3 加入直播间
- **路径**: `POST /api/v1/live/rooms/:roomId/viewers/join`
- **描述**: 加入直播间观看
- **认证**: 需要JWT认证
- **请求体**:
```json
{
  "platform": "web" // web, mobile, app
}
```
- **响应**: 返回观看者信息

#### 3.4 离开直播间
- **路径**: `POST /api/v1/live/rooms/:roomId/viewers/leave`
- **描述**: 离开直播间
- **认证**: 需要JWT认证
- **响应**: 离开成功确认

#### 3.5 心跳保活
- **路径**: `POST /api/v1/live/rooms/:roomId/viewers/heartbeat`
- **描述**: 发送心跳保持观看状态
- **认证**: 需要JWT认证
- **响应**: 心跳成功确认

### 4. 聊天管理

#### 4.1 获取聊天记录
- **路径**: `GET /api/v1/live/rooms/:roomId/chats`
- **描述**: 获取直播间的聊天记录
- **认证**: 无需认证
- **查询参数**:
  - `page`: 页码
  - `size`: 每页大小
  - `before`: 时间戳，获取此时间之前的消息
- **响应**: 返回聊天消息列表

#### 4.2 获取最近消息
- **路径**: `GET /api/v1/live/rooms/:roomId/chats/recent`
- **描述**: 获取最近的聊天消息
- **认证**: 无需认证
- **查询参数**:
  - `limit`: 消息数量限制
- **响应**: 返回最近的聊天消息

#### 4.3 发送消息
- **路径**: `POST /api/v1/live/rooms/:roomId/chats/message`
- **描述**: 发送聊天消息
- **认证**: 需要JWT认证
- **请求体**:
```json
{
  "message": "聊天消息内容"
}
```
- **响应**: 返回发送的消息信息

#### 4.4 发送礼物
- **路径**: `POST /api/v1/live/rooms/:roomId/chats/gift`
- **描述**: 发送礼物
- **认证**: 需要JWT认证
- **请求体**:
```json
{
  "gift_id": 1,
  "gift_count": 1
}
```
- **响应**: 返回礼物发送确认

#### 4.5 删除消息
- **路径**: `DELETE /api/v1/live/rooms/:roomId/chats/:messageId`
- **描述**: 删除聊天消息
- **认证**: 需要JWT认证（发送者或管理员）
- **响应**: 删除成功确认

#### 4.6 发送系统消息
- **路径**: `POST /api/v1/live/rooms/:roomId/chats/system/message`
- **描述**: 发送系统消息
- **认证**: 需要JWT认证（管理员）
- **请求体**:
```json
{
  "message": "系统消息内容"
}
```
- **响应**: 返回系统消息信息

### 5. 推流管理

#### 5.1 获取推流信息
- **路径**: `GET /api/v1/live/publish/:roomId/info`
- **描述**: 获取房间的推流信息
- **认证**: 需要JWT认证（房主）
- **响应**: 返回推流地址、流密钥等信息

#### 5.2 生成推流地址
- **路径**: `POST /api/v1/live/publish/:roomId/url`
- **描述**: 生成推流地址
- **认证**: 需要JWT认证（房主）
- **响应**: 返回推流URL

#### 5.3 准备推流
- **路径**: `POST /api/v1/live/publish/:roomId/prepare`
- **描述**: 准备推流
- **认证**: 需要JWT认证（房主）
- **响应**: 推流准备确认

#### 5.4 开始推流
- **路径**: `POST /api/v1/live/publish/:roomId/start`
- **描述**: 开始推流
- **认证**: 需要JWT认证（房主）
- **响应**: 推流开始确认

#### 5.5 停止推流
- **路径**: `POST /api/v1/live/publish/:roomId/stop`
- **描述**: 停止推流
- **认证**: 需要JWT认证（房主）
- **响应**: 推流停止确认

#### 5.6 暂停推流
- **路径**: `POST /api/v1/live/publish/:roomId/pause`
- **描述**: 暂停推流
- **认证**: 需要JWT认证（房主）
- **响应**: 推流暂停确认

#### 5.7 恢复推流
- **路径**: `POST /api/v1/live/publish/:roomId/resume`
- **描述**: 恢复推流
- **认证**: 需要JWT认证（房主）
- **响应**: 推流恢复确认

#### 5.8 更新推流质量
- **路径**: `PUT /api/v1/live/publish/:roomId/quality`
- **描述**: 更新推流质量设置
- **认证**: 需要JWT认证（房主）
- **请求体**:
```json
{
  "resolution": "1920x1080",
  "bitrate": 2000,
  "frame_rate": 30,
  "audio_bitrate": 128,
  "audio_sample": 44100
}
```
- **响应**: 更新成功确认

#### 5.9 测试设备
- **路径**: `POST /api/v1/live/publish/:roomId/device/test`
- **描述**: 测试推流设备
- **认证**: 需要JWT认证（房主）
- **响应**: 设备测试结果

#### 5.10 获取设备状态
- **路径**: `GET /api/v1/live/publish/:roomId/device/status`
- **描述**: 获取推流设备状态
- **认证**: 需要JWT认证（房主）
- **响应**: 返回设备状态信息

### 6. SRS认证回调

#### 6.1 推流认证回调
- **路径**: `POST /api/v1/live/auth/publish`
- **描述**: SRS推流认证回调
- **认证**: 无需认证（SRS服务器调用）
- **请求体**: SRS认证参数
- **响应**: 认证结果

#### 6.2 播放认证回调
- **路径**: `POST /api/v1/live/auth/play`
- **描述**: SRS播放认证回调
- **认证**: 无需认证（SRS服务器调用）
- **请求体**: SRS认证参数
- **响应**: 认证结果

## API v2 接口

### WebSocket v2 路由
- **路径**: `/api/v2/live/ws`
- **描述**: WebSocket v2版本的连接端点
- **详细说明**: 请参考WebSocket API文档

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未认证或认证失败 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 注意事项

1. 所有需要认证的接口都必须在请求头中包含有效的JWT Token
2. 时间戳格式统一使用ISO 8601格式
3. 分页参数page从1开始计数
4. 推流相关接口需要确保房间状态正确
5. 聊天消息长度限制为500字符
6. 礼物数量限制为1-999个
