# 用户管理相关未开发API

## 1. 用户信息相关

### 1.1 获取用户列表
- **接口描述**：获取平台所有用户列表
- **前端调用位置**：`/frontend/src/views/admin/UserManagement.vue`
- **状态**：未实现（当前使用模拟数据）
- **建议接口路径**：`/api/admin/users`
- **请求方法**：GET
- **请求参数**：
  - page: 页码
  - pageSize: 每页数量
  - keyword: 搜索关键词
  - role: 角色筛选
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
          "email": "zhang@example.com",
          "role": "student",
          "status": "active",
          "createdAt": "2024-01-10",
          "lastLogin": "2024-01-15"
        }
      ],
      "total": 100
    }
  }
  ```

### 1.2 切换用户状态
- **接口描述**：启用/禁用用户账号
- **前端调用位置**：`/frontend/src/views/admin/UserManagement.vue`
- **状态**：未实现（当前仅前端修改状态）
- **建议接口路径**：`/api/admin/users/{id}/status`
- **请求方法**：PUT
- **请求参数**：
  - status: 'active' 或 'inactive'
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "操作成功",
    "data": {
      "id": 1,
      "status": "inactive"
    }
  }
  ```

### 1.3 获取用户个人资料
- **接口描述**：获取用户详细信息
- **前端调用位置**：`/frontend/src/views/student/Dashboard.vue`、`/frontend/src/views/teacher/Dashboard.vue`
- **状态**：部分实现（需要完善）
- **建议接口路径**：`/api/users/profile`
- **请求方法**：GET
- **响应数据**：
  ```json
  {
    "code": 200,
    "message": "成功",
    "data": {
      "id": 1,
      "name": "张小明",
      "email": "zhang@example.com",
      "avatar": "url",
      "role": "student",
      "real_name": "张三"
    }
  }
  ```