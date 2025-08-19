# 通知服务 API 实现记录

## 修改日期
${new Date().toISOString()}

## 修改内容
1. 添加通知相关类型定义文件: `src/types/notice.ts`
2. 实现通知API接口文件: `src/api/notice.ts`

## 类型定义说明
在`src/types/notice.ts`中定义了以下类型:
- `NoticeType`: 通知类型枚举(SYSTEM, ACTIVITY, MESSAGE, REMINDER, WARNING, OTHER)
- `Notice`: 通知对象接口
- 请求参数接口: `GetNoticesParams`
- 响应数据接口: `GetNoticesResponse`, `GetNoticeDetailResponse`, `MarkNoticeAsReadResponse`, `MarkAllNoticesAsReadResponse`, `DeleteNoticeResponse`, `HealthCheckResponse`

## API接口说明
在`src/api/notice.ts`中实现了以下接口:
- `healthCheck`: 健康检查接口
- `getNotices`: 获取用户通知列表
- `getNoticeDetail`: 获取通知详情
- `markNoticeAsRead`: 标记通知为已读
- `markAllNoticesAsRead`: 标记所有通知为已读
- `deleteNotice`: 删除通知

## 注意事项
1. API接口基于通知服务API文档实现
2. 接口遵循项目中现有的API实现模式
3. 除健康检查接口外，所有接口均需要JWT认证
4. 所有接口均使用`@/utils/request`工具发送请求
5. 请求和响应数据类型均已定义并导出