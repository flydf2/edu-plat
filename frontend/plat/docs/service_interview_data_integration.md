# 面试数据整合文档

## 功能描述

根据提供的API响应，系统需要在申请管理页面(Applications.vue)中整合和展示与申请相关的面试信息。面试数据与申请数据通过application_id字段进行关联。

## API响应分析

GET http://localhost:8080/api/v1/interviews/my接口返回的面试数据包含以下关键信息：

```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "total": 1,
    "page": 1,
    "page_size": 10,
    "list": [
      {
        "id": 1,
        "task_id": 4,
        "application_id": 14,
        "interviewer_id": 8,
        "interviewee_id": 10,
        "scheduled_at": "2025-08-03T00:00:00+08:00",
        "duration": 30,
        "type": "online",
        "status": "pending",
        "location": "123123",
        "meeting_link": "12312312",
        "notes": "3123123123123",
        "created_at": "2025-08-22T13:38:29+08:00",
        "updated_at": "2025-08-22T13:38:29+08:00",
        "task": {...},
        "application": {...}
      }
    ]
  }
}
```

## 数据结构分析

从代码中可以看出：

1. `Application` 接口定义在application.ts中，包含了申请的基本信息。
2. `Interview` 接口定义在interview.ts中，包含了面试的基本信息，其中包含了application_id字段用于与申请关联。
3. applicationAPI中已有`getInterviewRecords`方法用于获取指定申请的面试记录。

## 实现方案

我将在Applications.vue组件中添加功能，用于在申请详情弹窗中显示与该申请相关的面试信息。具体实现包括：

1. 在组件中添加加载面试记录的方法
2. 在申请详情弹窗中添加面试信息展示区域
3. 当打开申请详情时，同时加载并显示相关的面试记录

## 验证步骤

1. 确保本地开发服务器运行正常
2. 访问申请管理页面
3. 查看任意申请的详情，确认面试信息正确显示