# 教师仪表板任务类型修复记录

## 问题描述
在教师仪表板中，调用任务接口获取待办任务时，接口返回的数据结构与代码中使用的字段不匹配，导致任务显示异常。

## 接口返回数据结构
```json
{
  "code": 200,
  "data": {
    "list": [
      {
        "id": 28,
        "user_id": 10,
        "task_type": "one_on_one",
        "title": "英语口语高级培训",
        "description": "针对有英语基础的学习者，提升口语表达能力和商务英语应用。",
        "subject": "english",
        "grade": "university",
        "level": "",
        "location": {
          "address": "上海市浦东新区陆家嘴",
          "latitude": 31.2304,
          "longitude": 121.501,
          "radius": 5
        },
        "schedule": {
          "start_date": "2025-08-22T00:00:00+08:00",
          "end_date": "2025-10-21T00:00:00+08:00",
          "duration": 120,
          "frequency": "once",
          "preferred_times": ["周一,周二,周三,周四,周五"]
        },
        "price": {
          "amount": 300,
          "unit": "per_session"
        },
        "payment_methods": [],
        "student_count": 1,
        "requirements": "提升英语口语流利度，掌握商务英语表达技巧。",
        "objectives": "",
        "teaching_methods": "",
        "commitments": "",
        "status": "active",
        "applications_count": 0,
        "created_at": "2025-08-22T08:13:42+08:00",
        "updated_at": "2025-08-22T08:13:42+08:00"
      }
    ],
    "total": 2,
    "page": 1,
    "pageSize": 10
  },
  "message": "获取成功"
}
```

## 问题分析
1. **字段不匹配**：
   - 接口返回 `task_type`，代码中使用 `type`
   - 接口返回 `schedule.start_date` 和 `schedule.end_date`，代码中使用 `due_date`
   - 接口返回 `status: "active"`，代码中判断 `status === 'completed'`

2. **类型限制**：
   - 原 `UpcomingTask` 接口限制 `type` 字段为 `'assignment' | 'exam' | 'meeting' | 'other'`
   - 接口实际返回 `'one_on_one' | 'small_group' | 'large_lecture'` 等类型

## 修复方案
1. **更新字段映射**：
   ```typescript
   upcomingTasks.value = tasksData.map((task: any) => ({
     id: task.id,
     title: task.title,
     description: task.description,
     type: task.task_type,  // 从 task_type 映射到 type
     dueDate: task.schedule?.end_date || task.schedule?.start_date,  // 使用 schedule 中的日期
     completed: task.status === 'completed'  // 保持原有逻辑
   }))
   ```

2. **扩展类型支持**：
   - 将 `UpcomingTask.type` 从联合类型改为 `string`
   - 在 `getTaskTypeColor`、`getTaskTypeName`、`getTaskIcon` 函数中添加对新类型的支持

3. **新增任务类型映射**：
   ```typescript
   case 'one_on_one': return '一对一辅导'
   case 'small_group': return '小班教学'
   case 'large_lecture': return '大班讲座'
   ```

4. **集成真实API调用**：
   - 在 `markAsCompleted` 函数中调用 `taskAPI.changeTaskStatus` 接口
   - 使用 `TaskStatus.COMPLETED` 枚举值更新任务状态
   - 保持本地状态同步

## 修复后的效果
- 任务类型正确显示（如"一对一辅导"、"小班教学"等）
- 任务日期正确显示（使用课程结束日期或开始日期）
- 任务状态正确判断
- 支持所有接口返回的任务类型

## 修改文件
- `src/views/teacher/Dashboard.vue`

## 修改时间
2025年1月

## 注意事项
- 保持了原有的任务完成状态逻辑
- 扩展了任务类型支持，不影响现有功能
- 使用可选链操作符确保数据安全
