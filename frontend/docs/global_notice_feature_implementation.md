# 通知功能前端实现文档

## 修改日期
2023年10月25日

## 功能概述
本文档记录了通知功能的前端实现细节，包括路由配置、页面组件开发、API接口使用及类型定义。该功能为管理员、学生和教师三个角色提供通知管理能力，包括查看通知列表、筛选通知、标记已读、删除通知和查看通知详情等功能。

## 路由配置
### 管理员路由
```javascript
// 通知管理
{
  path: 'notifications',
  name: 'AdminNotifications',
  component: () => import('../views/notice/NotificationList.vue'),
  meta: {
    title: '通知管理',
    requiresAuth: true,
    role: 'admin'
  }
},
{
  path: 'notifications/:id',
  name: 'AdminNotificationDetail',
  component: () => import('../views/notice/NotificationDetail.vue'),
  meta: {
    title: '通知详情',
    requiresAuth: true,
    role: 'admin'
  }
}
```

### 学生路由
```javascript
// 消息中心
{
  path: 'notifications',
  name: 'StudentNotifications',
  component: () => import('../views/notice/NotificationList.vue'),
  meta: {
    title: '我的通知',
    requiresAuth: true,
    role: 'student'
  }
},
{
  path: 'notifications/:id',
  name: 'StudentNotificationDetail',
  component: () => import('../views/notice/NotificationDetail.vue'),
  meta: {
    title: '通知详情',
    requiresAuth: true,
    role: 'student'
  }
}
```

### 教师路由
```javascript
// 通知管理
{
  path: 'notifications',
  name: 'TeacherNotifications',
  component: () => import('../views/notice/NotificationList.vue'),
  meta: {
    title: '我的通知',
    requiresAuth: true,
    role: 'teacher'
  }
},
{
  path: 'notifications/:id',
  name: 'TeacherNotificationDetail',
  component: () => import('../views/notice/NotificationDetail.vue'),
  meta: {
    title: '通知详情',
    requiresAuth: true,
    role: 'teacher'
  }
}
```

## 页面组件
### NotificationList.vue
通知列表组件，实现了以下功能：
- 通知类型筛选（全部类型、系统通知、活动通知等）
- 阅读状态筛选（全部状态、已读、未读）
- 分页展示通知列表
- 标记单条通知为已读（查看详情时自动标记）
- 标记所有通知为已读
- 删除单条通知
- 管理员角色支持批量删除通知
- 点击查看通知详情

### NotificationDetail.vue
通知详情组件，实现了以下功能：
- 展示通知标题、类型、创建时间
- 展示通知内容（支持HTML格式）
- 返回列表按钮

## API接口使用
### 引入的API接口
```typescript
import {
  getNotices,
  markNoticeAsRead,
  markAllNoticesAsRead,
  deleteNotice as deleteNoticeApi,
  getNoticeDetail
} from '@/api/notice';
```

### 主要API调用
1. 获取通知列表
```typescript
const fetchNotices = async () => {
  loading.value = true;
  try {
    const response = await getNotices(searchParams.value);
    notices.value = response;
  } catch (error) {
    ElMessage.error('获取通知列表失败');
    console.error('Failed to fetch notices:', error);
  } finally {
    loading.value = false;
  }
};
```

2. 获取通知详情
```typescript
const fetchNoticeDetail = async () => {
  if (!id.value) {
    ElMessage.error('通知ID不存在');
    loading.value = false;
    return;
  }

  loading.value = true;
  try {
    const response = await getNoticeDetail(Number(id.value));
    notice.value = response;
  } catch (error) {
    ElMessage.error('获取通知详情失败');
    console.error('Failed to fetch notice detail:', error);
  } finally {
    loading.value = false;
  }
};
```

3. 标记通知为已读
```typescript
markNoticeAsRead(id)
  .then(() => {
    router.push({
      path: `${route.path}/${id}`,
    });
    fetchNotices();
  })
  .catch((error) => {
    ElMessage.error('标记已读失败');
    console.error('Failed to mark notice as read:', error);
  });
```

4. 删除通知
```typescript
deleteNoticeApi(id)
  .then((response) => {
    ElMessage.success(response.message);
    fetchNotices();
  })
  .catch((error) => {
    ElMessage.error('删除通知失败');
    console.error('Failed to delete notice:', error);
  });
```

## 类型定义
### 引入的类型
```typescript
import type {
  GetNoticesParams,
  GetNoticesResponse,
  Notice,
  NoticeType,
  GetNoticeDetailResponse
} from '@/types/notice';
```

### 主要类型说明
1. `NoticeType` 枚举：定义通知类型（系统通知、活动通知、消息通知等）
2. `Notice` 接口：定义通知对象结构（id、标题、内容、类型等）
3. `GetNoticesParams` 接口：定义获取通知列表的请求参数（分页、筛选条件等）
4. `GetNoticesResponse` 接口：定义获取通知列表的响应数据（列表、总数、分页信息等）
5. `GetNoticeDetailResponse` 接口：定义获取通知详情的响应数据（继承自Notice）

## 技术要点
1. 使用Element Plus组件库实现UI界面
2. 使用Vue 3的Composition API进行组件开发
3. 使用Vue Router进行路由管理
4. 使用TypeScript进行类型约束
5. 响应式布局适配不同屏幕尺寸
6. 权限控制：根据用户角色显示不同的操作按钮
7. 异步数据处理：使用async/await处理API请求
8. 状态管理：使用ref和computed管理组件状态

## 注意事项
1. 所有接口调用需携带JWT认证令牌
2. 通知内容支持HTML格式，需注意XSS防护
3. 批量删除操作需谨慎，建议添加二次确认
4. 分页参数需与后端保持一致
5. 组件加载状态需合理展示，提升用户体验