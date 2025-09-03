# 消息服务API更新日志

## 更新概述
本次更新根据后端API文档 `/docs/api/message_api_documentation.md` 对前端消息服务API进行了全面升级，使其与后端接口规范完全一致。

## 更新时间
2024-12-30

## 主要变更内容

### 1. 新增聊天室相关接口
- **创建私聊**: `createPrivateChat(params)`
- **创建群聊**: `createGroupChat(params)`
- **获取聊天室详情**: `getChatDetail(chatId)`
- **获取用户聊天列表**: `getUserChats(params)`
- **添加聊天成员**: `addChatMember(chatId, params)`
- **移除聊天成员**: `removeChatMember(chatId, userId)`
- **离开聊天室**: `leaveChat(chatId)`
- **删除聊天会话**: `deleteChatSession(chatId)`

### 2. 消息接口更新
- **发送消息**: `sendMessage(params)` - 新增接口
- **获取聊天消息**: `getChatMessages(chatId, params)` - 新增接口
- **删除消息**: `deleteMessage(messageId)` - 更新URL格式
- **标记消息已读**: `markMessageAsRead(messageId)` - 更新HTTP方法为POST
- **获取未读消息数量**: `getUnreadCount(chatId)` - 新增接口
- **获取总未读消息数量**: `getTotalUnreadCount()` - 新增接口

### 3. 接口结构变更

#### 消息数据结构更新
```typescript
// 旧结构
interface Message {
  id: number
  type: 'system' | 'course' | 'order' | 'warning' | 'info'
  title: string
  content: string
  fullContent: string
  isRead: boolean
  createdAt: string
  actionUrl?: string
  actionText?: string
}

// 新结构
interface Message {
  id: number
  chat_id: number
  sender_id: number
  content: string
  type: 'text' | 'image' | 'file' | 'system'
  created_at: string
  is_read: boolean
}
```

#### 新增聊天室接口
```typescript
interface Chat {
  id: number
  name: string
  type: 'private' | 'group'
  description: string
  created_by: number
  created_at: string
  members?: ChatMember[]
  last_message?: string
  last_message_time?: string
  unread_count?: number
}

interface ChatMember {
  id: number
  username: string
  nickname: string
  role: 'admin' | 'member'
}
```

### 4. 向后兼容性
为了保持向后兼容，旧的消息接口（系统通知相关）仍然保留：
- `getSystemMessages()`
- `markSystemMessageAsRead()`
- `deleteSystemMessage()`
- `batchDeleteSystemMessages()`

### 5. URL路径更新
- 消息相关接口：从 `/api/v1/messages` 改为 `/messages`
- 聊天室相关接口：统一使用 `/chats` 前缀
- 统计接口：统一使用 `/stats` 前缀

## 使用示例

### 创建私聊并发送消息
```typescript
// 1. 创建私聊
const chat = await messageAPI.createPrivateChat({ user_id: 2 })

// 2. 发送消息
const message = await messageAPI.sendMessage({
  chat_id: chat.id,
  content: '你好！',
  type: 'text'
})

// 3. 获取消息列表
const messages = await messageAPI.getChatMessages(chat.id)
```

### 创建群聊
```typescript
const groupChat = await messageAPI.createGroupChat({
  name: '项目讨论群',
  description: '讨论项目相关事宜',
  member_ids: [2, 3, 4]
})
```

### 获取用户聊天列表
```typescript
const chatList = await messageAPI.getUserChats({
  page: 1,
  pageSize: 10
})
```

## 注意事项

1. **认证方式**：所有接口都需要JWT Token认证
2. **错误处理**：使用统一的错误处理机制，包含详细的错误提示
3. **分页参数**：支持分页查询，默认page=1, pageSize=10
4. **时间格式**：使用ISO 8601格式的时间字符串
5. **类型安全**：所有接口都使用TypeScript进行类型定义

## 测试建议

1. 测试私聊创建和消息发送
2. 测试群聊创建、成员管理
3. 测试消息分页查询
4. 测试未读消息统计
5. 测试聊天室删除和离开功能
6. 验证旧接口的向后兼容性

## 后续计划

1. 更新消息相关的UI组件以使用新接口
2. 添加实时消息推送功能
3. 优化消息加载和分页体验
4. 添加消息搜索功能