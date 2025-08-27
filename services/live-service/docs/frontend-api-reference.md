# 前端API接口文档

## 概述

本文档记录了直播服务前端应用中的API接口设计和实现，包括直播相关API和用户相关API的完整定义。

**文档版本**: 1.0.0  
**更新日期**: 2025-08-26  
**适用项目**: service-edt-plat 直播服务前端

---

## 目录

1. [直播服务API (live.ts)](#直播服务api-livets)
2. [用户服务API (user.ts)](#用户服务api-userts)
3. [数据类型定义](#数据类型定义)
4. [错误处理机制](#错误处理机制)
5. [认证机制](#认证机制)

---

## 直播服务API (live.ts)

### 基础配置

```typescript
// 创建直播服务专用的axios实例
const liveRequest = axios.create({
  baseURL: import.meta.env.DEV ? 'http://localhost:8098/api/v1' : '/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})
```

**服务端口**: 8098  
**API版本**: v1  
**开发环境基础URL**: http://localhost:8098/api/v1  
**生产环境基础URL**: /api/v1

### 直播间管理API

#### 1. 获取直播间列表
- **接口**: `GET /live/rooms`
- **方法**: `liveAPI.getLiveRooms(params)`
- **参数**: `LiveRoomListParams`
- **返回**: `PaginationResponse<LiveRoom>`

#### 2. 获取直播间详情
- **接口**: `GET /live/rooms/{roomId}`
- **方法**: `liveAPI.getLiveRoomDetail(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<LiveRoom>`

#### 3. 搜索直播间
- **接口**: `GET /live/rooms/search`
- **方法**: `liveAPI.searchLiveRooms(keyword, params)`
- **参数**: `keyword: string, params: Omit<LiveRoomListParams, 'keyword'>`
- **返回**: `PaginationResponse<LiveRoom>`

#### 4. 创建直播间
- **接口**: `POST /live/rooms`
- **方法**: `liveAPI.createLiveRoom(data)`
- **参数**: `CreateLiveRoomParams`
- **返回**: `ApiResponse<LiveRoom>`
- **需要认证**: ✅

#### 5. 更新直播间
- **接口**: `PUT /live/rooms/{roomId}`
- **方法**: `liveAPI.updateLiveRoom(roomId, data)`
- **参数**: `roomId: string, data: UpdateLiveRoomParams`
- **返回**: `ApiResponse<LiveRoom>`
- **需要认证**: ✅

#### 6. 删除直播间
- **接口**: `DELETE /live/rooms/{roomId}`
- **方法**: `liveAPI.deleteLiveRoom(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<any>`
- **需要认证**: ✅

### 直播控制API

#### 1. 开始直播
- **接口**: `POST /live/rooms/{roomId}/start`
- **方法**: `liveAPI.startLive(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<LiveRoom>`
- **需要认证**: ✅

#### 2. 结束直播
- **接口**: `POST /live/rooms/{roomId}/stop`
- **方法**: `liveAPI.stopLive(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<LiveRoom>`
- **需要认证**: ✅

#### 3. 暂停直播
- **接口**: `POST /live/rooms/{roomId}/pause`
- **方法**: `liveAPI.pauseLive(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<LiveRoom>`
- **需要认证**: ✅

#### 4. 获取我的直播间
- **接口**: `GET /live/rooms/my`
- **方法**: `liveAPI.getMyRooms(params)`
- **参数**: `{ page?: number; page_size?: number }`
- **返回**: `PaginationResponse<LiveRoom>`
- **需要认证**: ✅

### 互动功能API

#### 1. 点赞直播间
- **接口**: `POST /live/rooms/{roomId}/like`
- **方法**: `liveAPI.likeRoom(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<any>`

#### 2. 分享直播间
- **接口**: `POST /live/rooms/{roomId}/share`
- **方法**: `liveAPI.shareRoom(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<any>`

#### 3. 获取直播间统计
- **接口**: `GET /live/rooms/{roomId}/stats`
- **方法**: `liveAPI.getRoomStats(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<any>`

### 观众管理API

#### 1. 加入直播间
- **接口**: `POST /live/rooms/{roomId}/viewers/join`
- **方法**: `viewerAPI.joinRoom(roomId, data)`
- **参数**: `roomId: string, data: JoinRoomParams`
- **返回**: `ApiResponse<LiveViewer>`

#### 2. 离开直播间
- **接口**: `POST /live/rooms/{roomId}/viewers/leave`
- **方法**: `viewerAPI.leaveRoom(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<any>`

#### 3. 心跳保活
- **接口**: `POST /live/rooms/{roomId}/viewers/heartbeat`
- **方法**: `viewerAPI.heartbeat(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<any>`

#### 4. 获取观众列表
- **接口**: `GET /live/rooms/{roomId}/viewers`
- **方法**: `viewerAPI.getRoomViewers(roomId, params)`
- **参数**: `roomId: string, params: { page?: number; page_size?: number }`
- **返回**: `PaginationResponse<LiveViewer>`

#### 5. 获取观看人数
- **接口**: `GET /live/rooms/{roomId}/viewers/count`
- **方法**: `viewerAPI.getViewerCount(roomId)`
- **参数**: `roomId: string`
- **返回**: `ApiResponse<{ count: number; room_id: string }>`

### 聊天功能API

#### 1. 发送消息
- **接口**: `POST /live/rooms/{roomId}/chats/message`
- **方法**: `chatAPI.sendMessage(roomId, data)`
- **参数**: `roomId: string, data: SendMessageParams`
- **返回**: `ApiResponse<LiveChat>`

#### 2. 发送礼物
- **接口**: `POST /live/rooms/{roomId}/chats/gift`
- **方法**: `chatAPI.sendGift(roomId, data)`
- **参数**: `roomId: string, data: SendGiftParams`
- **返回**: `ApiResponse<LiveChat>`

#### 3. 删除消息
- **接口**: `DELETE /live/rooms/{roomId}/chats/{messageId}`
- **方法**: `chatAPI.deleteMessage(roomId, messageId)`
- **参数**: `roomId: string, messageId: string`
- **返回**: `ApiResponse<any>`

#### 4. 获取聊天记录
- **接口**: `GET /live/rooms/{roomId}/chats`
- **方法**: `chatAPI.getRoomChats(roomId, params)`
- **参数**: `roomId: string, params: { page?: number; page_size?: number }`
- **返回**: `PaginationResponse<LiveChat>`

#### 5. 获取最近消息
- **接口**: `GET /live/rooms/{roomId}/chats/recent`
- **方法**: `chatAPI.getRecentChats(roomId, limit)`
- **参数**: `roomId: string, limit: number = 20`
- **返回**: `ApiResponse<LiveChat[]>`

#### 6. 发送系统消息
- **接口**: `POST /live/rooms/{roomId}/chats/system/message`
- **方法**: `chatAPI.sendSystemMessage(roomId, message)`
- **参数**: `roomId: string, message: string`
- **返回**: `ApiResponse<LiveChat>`

### 分类管理API

#### 1. 获取分类列表
- **方法**: `liveAPI.getCategories()`
- **返回**: 模拟数据（后端暂未实现）
- **说明**: 当前返回硬编码的分类数据

---

## 用户服务API (user.ts)

### 基础配置

```typescript
// 创建用户服务专用的axios实例
const userRequest = axios.create({
  baseURL: import.meta.env.DEV ? 'http://localhost:7080/api/v1' : '/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})
```

**服务端口**: 7080  
**API版本**: v1  
**开发环境基础URL**: http://localhost:7080/api/v1  
**生产环境基础URL**: /api/v1

### 用户管理API

#### 1. 获取用户个人信息
- **接口**: `GET /users/profile`
- **方法**: `userAPI.getUserProfile()`
- **参数**: 无
- **返回**: `StandardApiResponse<UserInfo>`
- **需要认证**: ✅

#### 2. 更新用户个人信息
- **接口**: `PUT /users/profile`
- **方法**: `userAPI.updateUserProfile(data)`
- **参数**: `data: Partial<UserInfo>`
- **返回**: `StandardApiResponse<UserInfo>`
- **需要认证**: ✅

#### 3. 修改密码
- **接口**: `PUT /users/password`
- **方法**: `userAPI.changePassword(data)`
- **参数**: `data: { old_password: string, new_password: string }`
- **返回**: `StandardApiResponse<any>`
- **需要认证**: ✅

#### 4. 上传头像
- **接口**: `POST /users/avatar`
- **方法**: `userAPI.uploadAvatar(file)`
- **参数**: `file: File`
- **返回**: `StandardApiResponse<{ url: string }>`
- **需要认证**: ✅
- **Content-Type**: `multipart/form-data`

---

## 数据类型定义

### 基础响应类型

```typescript
// 基础响应类型
interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

// 分页响应类型
interface PaginationResponse<T> {
  code: number
  message: string
  data: {
    rooms?: T[]
    viewers?: T[]
    chats?: T[]
    pagination: {
      page: number
      page_size: number
      total: number
    }
  }
}
```

### 直播间相关类型

```typescript
// 直播间数据类型
interface LiveRoom {
  id: number
  room_id: string
  user_id: number
  title: string
  description: string
  cover_image: string
  category: string
  tags: string
  status: 'created' | 'live' | 'paused' | 'ended'
  stream_key: string
  stream_url: string
  play_url: string
  hls_play_url: string
  record_url: string
  viewer_count: number
  like_count: number
  share_count: number
  duration: number
  max_viewers: number
  is_recording: boolean
  is_public: boolean
  started_at?: string
  ended_at?: string
  created_at: string
  updated_at: string
  user?: {
    id: number
    username: string
    avatar?: string
  }
  // 前端展示用的计算属性
  host_name?: string
  host_avatar?: string
  host_id?: string
}

// 创建直播间参数
interface CreateLiveRoomParams {
  title: string
  description?: string
  category: string
  tags?: string
}

// 更新直播间参数
interface UpdateLiveRoomParams {
  title: string
  description?: string
  category: string
  tags?: string
}

// 直播间列表查询参数
interface LiveRoomListParams {
  page?: number
  page_size?: number
  category?: string
  status?: string
  keyword?: string
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}
```

### 观众相关类型

```typescript
// 观众数据类型
interface LiveViewer {
  id: number
  room_id: string
  user_id: number
  username: string
  avatar: string
  platform: string
  user_agent: string
  ip: string
  joined_at: string
  last_active_at: string
}

// 加入房间参数
interface JoinRoomParams {
  platform: string
}
```

### 聊天相关类型

```typescript
// 聊天消息类型
interface LiveChat {
  id: number
  room_id: string
  user_id: number
  username: string
  avatar: string
  message: string
  message_type: 'text' | 'gift' | 'system'
  gift_id?: number
  gift_count?: number
  created_at: string
}

// 发送消息参数
interface SendMessageParams {
  message: string
}

// 发送礼物参数
interface SendGiftParams {
  gift_id: number
  gift_count: number
}
```

---

## 错误处理机制

### 统一错误处理

两个API模块都使用统一的错误处理机制：

1. **响应拦截器**: 自动处理API响应和错误
2. **认证错误**: 自动处理401错误，清除登录状态
3. **错误提示**: 使用Element Plus的ElMessage显示错误信息
4. **统一响应**: 使用`handleApiResponse`工具处理响应格式

### 错误码处理

- **401**: 认证失败，自动跳转登录
- **网络错误**: 显示网络错误提示
- **业务错误**: 根据后端返回的message显示具体错误信息

---

## 认证机制

### JWT Token认证

所有需要认证的接口都会自动添加JWT Token：

```typescript
// 请求拦截器 - 添加认证token
request.interceptors.request.use(
  (config) => {
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers = config.headers || {}
      config.headers['Authorization'] = `Bearer ${authStore.token}`
    }
    return config
  }
)
```

### 认证状态管理

- 使用Pinia的`useAuthStore`管理认证状态
- Token存储在store中，支持持久化
- 认证失败时自动清除登录状态

---

## 兼容性方法

为保持向后兼容，提供了一些兼容性方法：

```typescript
// 兼容性方法 - 保持向后兼容
export const fetchLiveRoomDetail = liveAPI.getLiveRoomDetail
export const fetchCategories = liveAPI.getCategories
export const joinRoom = viewerAPI.joinRoom
export const leaveRoom = viewerAPI.leaveRoom
export const startLiveStream = liveAPI.startLive
export const pauseLiveStream = liveAPI.pauseLive
export const stopLiveStream = liveAPI.stopLive
export const resumeLiveStream = liveAPI.startLive
```

---

## 推流API支持

项目还包含推流相关的API接口，详见：

```typescript
// 导出推流API
export { publishAPI } from './publish'
export type * from './publish'
```

推流API提供了完整的直播推流功能，包括推流控制、设备管理、质量设置等功能。

---

## 注意事项

1. **环境配置**: 开发环境和生产环境使用不同的baseURL
2. **端口分离**: 直播服务(8098)和用户服务(7080)使用不同端口
3. **类型安全**: 所有接口都有完整的TypeScript类型定义
4. **错误处理**: 统一的错误处理和用户提示机制
5. **认证机制**: 自动化的JWT Token管理
6. **响应处理**: 使用统一的API响应处理工具

---

**文档维护**: 本文档应随API接口的变更及时更新