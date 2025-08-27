# API文件更新日志

## 文档信息

- **项目**: service-edt-plat 直播服务
- **更新日期**: 2025-08-26
- **操作人**: 系统自动保存
- **操作类型**: 前端API文件备份和文档化

## 保存的文件

### 1. 前端API接口文档
- **文件路径**: `/docs/frontend-api-reference.md`
- **文件类型**: Markdown文档
- **内容**: 完整的前端API接口文档，包含所有接口的详细说明、参数、返回值等信息
- **主要内容**:
  - 直播服务API接口文档 (live.ts)
  - 用户服务API接口文档 (user.ts)
  - 数据类型定义
  - 错误处理机制
  - 认证机制说明

### 2. 直播API源码备份
- **文件路径**: `/docs/api-live-ts-backup.ts`
- **文件类型**: TypeScript源码
- **原始位置**: `/frontend-live/src/api/live.ts`
- **内容**: 完整的直播服务API接口实现代码
- **主要功能**:
  - 直播间管理API (liveAPI)
  - 观众管理API (viewerAPI)
  - 聊天功能API (chatAPI)
  - 推流API集成
  - 统一错误处理和认证机制

### 3. 用户API源码备份
- **文件路径**: `/docs/api-user-ts-backup.ts`
- **文件类型**: TypeScript源码
- **原始位置**: `/frontend-live/src/api/user.ts`
- **内容**: 完整的用户服务API接口实现代码
- **主要功能**:
  - 用户个人信息管理
  - 密码修改
  - 头像上传
  - 统一错误处理和认证机制

## 技术特点

### API设计特点
1. **服务分离**: 直播服务(8098端口)和用户服务(7080端口)独立配置
2. **类型安全**: 完整的TypeScript类型定义
3. **统一认证**: JWT Token自动管理
4. **错误处理**: 统一的错误处理和用户提示机制
5. **响应处理**: 使用统一的API响应处理工具

### 架构优势
1. **模块化设计**: 按功能模块分离API接口
2. **配置灵活**: 开发环境和生产环境自动切换
3. **向后兼容**: 提供兼容性方法保持向后兼容
4. **扩展性**: 支持推流API等功能扩展

## 接口统计

### 直播服务API (live.ts)
- **直播间管理**: 9个接口
- **观众管理**: 5个接口
- **聊天功能**: 6个接口
- **互动功能**: 3个接口
- **总计**: 23个主要接口

### 用户服务API (user.ts)
- **用户管理**: 4个接口
- **总计**: 4个主要接口

## 依赖说明

### 外部依赖
- `axios`: HTTP请求库
- `element-plus`: UI组件库（错误提示）
- `@/store/modules/auth`: 认证状态管理
- `@/utils/apiHelper`: API响应处理工具

### 内部依赖
- 推流API模块 (`./publish`)
- 统一的类型定义和错误处理

## 使用说明

### 直播API使用示例
```typescript
import { liveAPI, viewerAPI, chatAPI } from '@/api/live'

// 获取直播间列表
const rooms = await liveAPI.getLiveRooms({ page: 1, page_size: 20 })

// 加入直播间
await viewerAPI.joinRoom(roomId, { platform: 'web' })

// 发送聊天消息
await chatAPI.sendMessage(roomId, { message: 'Hello!' })
```

### 用户API使用示例
```typescript
import { userAPI } from '@/api/user'

// 获取用户信息
const userInfo = await userAPI.getUserProfile()

// 更新用户信息
await userAPI.updateUserProfile({ nickname: 'New Name' })

// 修改密码
await userAPI.changePassword({ 
  old_password: 'old123', 
  new_password: 'new123' 
})
```

## 维护建议

1. **定期更新**: 当API接口发生变化时，及时更新文档和备份文件
2. **版本管理**: 为重要更新创建版本标记
3. **测试覆盖**: 确保所有API接口都有对应的测试用例
4. **文档同步**: 保持文档与实际代码的一致性

## 相关文档

- [推流功能使用指南](./PUBLISH_GUIDE.md)
- [项目README](../README.md)
- [后端API文档](../README.md#api接口)

---

**备注**: 本日志记录了API文件的完整备份和文档化过程，所有修改记录已保存在docs目录中，符合项目规范要求。