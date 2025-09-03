# 订单管理相关未开发API

## 1. 订单详情相关

### 1.1 获取订单详情
- **接口描述**：获取订单的详细信息
- **前端调用位置**：`/frontend/src/views/admin/OrderDetail.vue`
- **状态**：未实现（当前使用占位符）
- **建议接口路径**：`/api/admin/orders/{id}`
- **请求方法**：GET
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": {
      "order_no": "ORD20240715001",
      "user_id": 1,
      "total_amount": 999,
      "payment_method": "微信支付",
      "status": "paid",
      "created_at": "2024-07-15 10:30:00",
      "items": [
        {
          "course_id": 1,
          "course_name": "高等数学",
          "price": 999
        }
      ]
    }
  }
  ```

# 教师学生管理相关未开发API

## 1. 学生管理相关

### 1.1 获取教师的学生列表
- **接口描述**：获取报名教师课程的学生列表
- **前端调用位置**：`/frontend/src/views/teacher/StudentManagement.vue`
- **状态**：未实现（当前使用模拟数据）
- **建议接口路径**：`/api/teacher/students`
- **请求方法**：GET
- **请求参数**：
  - page: 页码
  - pageSize: 每页数量
  - keyword: 搜索关键词
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": {
      "list": [
        {
          "id": 1,
          "name": "张小明",
          "avatar": "url",
          "email": "zhang@example.com",
          "phone": "13800138000",
          "courseName": "高等数学",
          "enrollDate": "2024-07-10",
          "progress": 65
        }
      ],
      "total": 50
    }
  }
  ```

### 1.2 查看学生详情
- **接口描述**：查看学生的详细信息和学习情况
- **前端调用位置**：`/frontend/src/views/teacher/StudentManagement.vue`、`/frontend/src/views/teacher/Dashboard.vue`
- **状态**：未实现
- **建议接口路径**：`/api/teacher/students/{id}`
- **请求方法**：GET
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": {
      "id": 1,
      "name": "张小明",
      "avatar": "url",
      "email": "zhang@example.com",
      "phone": "13800138000",
      "courses": [
        {
          "id": 1,
          "name": "高等数学",
          "progress": 65,
          "enrollDate": "2024-07-10"
        }
      ]
    }
  }
  ```

### 1.3 发送消息给学生
- **接口描述**：教师给学生发送消息
- **前端调用位置**：`/frontend/src/views/teacher/StudentManagement.vue`
- **状态**：未实现（当前仅显示提示）
- **建议接口路径**：`/api/teacher/messages/send`
- **请求方法**：POST
- **请求参数**：
  ```json
  {
    "student_id": 1,
    "content": "您的作业已批改，请查收"
  }
  ```
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "发送成功",
    "data": {
      "message_id": 1
    }
  }
  ```