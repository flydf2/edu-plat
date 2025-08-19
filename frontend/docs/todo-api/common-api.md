# 公共功能相关未开发API

## 1. 联系我们相关

### 1.1 提交联系表单
- **接口描述**：提交联系我们表单数据
- **前端调用位置**：`/frontend/src/views/common/Contact.vue`
- **状态**：未实现（当前使用模拟数据）
- **建议接口路径**：`/api/contact/submit`
- **请求方法**：POST
- **请求参数**：
  ```json
  {
    "name": "张三",
    "email": "zhangsan@example.com",
    "subject": "咨询课程",
    "message": "我想了解高等数学课程的详细信息"
  }
  ```
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "留言发送成功，我们会尽快回复您",
    "data": null
  }
  ```

# 教师任务管理相关未开发API

## 1. 任务管理相关

### 1.1 获取教师待办任务
- **接口描述**：获取教师的待办任务列表
- **前端调用位置**：`/frontend/src/views/teacher/Dashboard.vue`
- **状态**：未实现（当前使用模拟数据）
- **建议接口路径**：`/api/teacher/tasks`
- **请求方法**：GET
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": [
      {
        "id": 1,
        "title": "批改作业",
        "description": "批改高等数学课程的作业",
        "due_date": "2024-07-16",
        "type": "assignment",
        "status": "pending"
      }
    ]
  }
  ```

### 1.2 标记任务完成
- **接口描述**：将任务标记为完成状态
- **前端调用位置**：`/frontend/src/views/teacher/Dashboard.vue`
- **状态**：未实现（当前仅前端修改状态）
- **建议接口路径**：`/api/teacher/tasks/{id}/complete`
- **请求方法**：PUT
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "任务已标记为完成",
    "data": {
      "id": 1,
      "status": "completed"
    }
  }
  ```