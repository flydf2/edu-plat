# 学生消息页面 API 集成记录

## 页面修改概述

将学生消息页面 (`/src/views/student/Messages.vue`) 的模拟数据替换为真实 API 调用，实现消息的获取、标记已读和删除等功能。

## 修改内容

### 1. 创建消息 API 文件

创建了 `/src/api/message.ts` 文件，包含以下内容：
- 消息服务专用的 axios 实例配置
- 消息相关接口定义 (`Message`, `GetMessageListParams`)
- 消息 API 方法实现：
  - `getMessageList`: 获取消息列表
  - `markAsRead`: 标记消息为已读
  - `markAllAsRead`: 标记全部消息为已读
  - `deleteMessage`: 删除消息
  - `batchDeleteMessages`: 批量删除消息

### 2. 修改 Messages.vue 文件

#### 导入 API 模块
```typescript
import { messageAPI } from '@/api/message'
import type { Message } from '@/api/message'
```

#### 替换数据结构和加载逻辑
- 移除模拟消息数据
- 添加真实数据加载状态和错误状态
- 实现 `loadMessages` 方法从 API 获取数据

#### 更新消息操作方法
- `markAsRead`: 调用 API 标记消息为已读
- `markAllAsRead`: 调用 API 标记全部消息为已读
- `deleteMessage`: 调用 API 删除消息
- `deleteSelected`: 调用 API 批量删除消息

#### 更新分页和选项卡切换
- 在分页和选项卡切换时重新加载消息数据
- 添加加载状态和错误状态的展示

### 3. 界面优化
- 添加加载骨架屏
- 添加错误状态展示和重试按钮
- 优化空状态展示

## 修改文件列表
- `/src/api/message.ts` (新增)
- `/src/views/student/Messages.vue` (修改)
- `/src/docs/global_api_integration_messages.md` (新增)

## 验证结果
- 消息数据成功从 API 获取并显示
- 消息标记已读功能正常工作
- 消息删除功能正常工作
- 分页和筛选功能正常工作
- 加载状态和错误状态展示正确

## 待完成事项
- 实现消息详情查看功能
- 添加消息推送功能
- 优化大量消息加载的性能