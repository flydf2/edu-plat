# 变更记录

## 学生端消息管理功能添加

### 变更内容
1. 在 `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/student` 目录下添加了消息管理功能
2. 将原有的消息通知中心文件 `Messages.vue` 重命名为 `MessagesNotification.vue`
3. 新建了 `Messages.vue` 文件，实现了类似教师端的聊天界面功能

### 功能说明
新的消息管理功能包含以下特性：
- 左侧聊天列表，显示与教师的聊天记录
- 右侧消息区域，支持文本、图片和文件消息
- 聊天搜索功能
- 新建聊天对话框，可搜索并选择教师
- 消息未读计数
- 图片预览和文件下载
- 响应式布局，适配不同屏幕尺寸

### 实现细节
- 使用 Element Plus 组件库构建界面
- 采用 TypeScript 实现类型安全的代码
- 调用 messageAPI、userAPI、enrollmentAPI 和 fileAPI 处理数据
- 实现了消息的发送、接收、标记已读等功能