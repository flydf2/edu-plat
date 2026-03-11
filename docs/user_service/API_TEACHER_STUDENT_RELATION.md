# 老师和学生关联关系管理接口文档

## 1. 接口概述

本接口集用于管理老师和学生之间的关联关系，包括添加学生、移除学生和更新关联状态等功能。

## 2. 接口列表

| 接口路径 | 方法 | 功能 |
|---------|------|------|
| `/api/v1/teachers/:id/students` | POST | 添加学生到老师 |
| `/api/v1/teachers/:id/students/:studentId` | DELETE | 从老师移除学生 |
| `/api/v1/teachers/:id/students/:studentId/status` | PUT | 更新关联状态 |
| `/api/v1/teachers/:id/students` | GET | 获取老师的学生列表（已实现） |

## 3. 接口详情

### 3.1 添加学生到老师

**请求信息**：
- **请求方法**：POST
- **请求路径**：`/api/v1/teachers/:id/students`
- **请求参数**：
  | 参数名 | 类型 | 位置 | 必填 | 描述 |
  |--------|------|------|------|------|
  | id | int64 | 路径 | 是 | 老师用户ID |
  | student_user_id | int64 | 请求体 | 是 | 学生用户ID |

**请求示例**：
```json
POST /api/v1/teachers/1/students
Content-Type: application/json

{
  "student_user_id": 2
}
```

**响应信息**：
- **成功响应**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": null
  }
  ```

- **错误响应**：
  ```json
  {
    "code": 400,
    "message": "无效的老师ID",
    "data": null
  }
  ```

  ```json
  {
    "code": 500,
    "message": "添加失败: 老师用户不存在",
    "data": null
  }
  ```

### 3.2 从老师移除学生

**请求信息**：
- **请求方法**：DELETE
- **请求路径**：`/api/v1/teachers/:id/students/:studentId`
- **请求参数**：
  | 参数名 | 类型 | 位置 | 必填 | 描述 |
  |--------|------|------|------|------|
  | id | int64 | 路径 | 是 | 老师用户ID |
  | studentId | int64 | 路径 | 是 | 学生用户ID |

**请求示例**：
```bash
DELETE /api/v1/teachers/1/students/2
```

**响应信息**：
- **成功响应**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": null
  }
  ```

- **错误响应**：
  ```json
  {
    "code": 400,
    "message": "无效的老师ID",
    "data": null
  }
  ```

  ```json
  {
    "code": 500,
    "message": "移除失败: 老师用户不存在",
    "data": null
  }
  ```

### 3.3 更新关联状态

**请求信息**：
- **请求方法**：PUT
- **请求路径**：`/api/v1/teachers/:id/students/:studentId/status`
- **请求参数**：
  | 参数名 | 类型 | 位置 | 必填 | 描述 |
  |--------|------|------|------|------|
  | id | int64 | 路径 | 是 | 老师用户ID |
  | studentId | int64 | 路径 | 是 | 学生用户ID |
  | status | string | 请求体 | 是 | 关联状态（active/inactive） |

**请求示例**：
```json
PUT /api/v1/teachers/1/students/2/status
Content-Type: application/json

{
  "status": "active"
}
```

**响应信息**：
- **成功响应**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": null
  }
  ```

- **错误响应**：
  ```json
  {
    "code": 400,
    "message": "无效的老师ID",
    "data": null
  }
  ```

  ```json
  {
    "code": 500,
    "message": "更新失败: 无效的状态值，只能是active或inactive",
    "data": null
  }
  ```

### 3.4 获取老师的学生列表

**请求信息**：
- **请求方法**：GET
- **请求路径**：`/api/v1/teachers/:id/students`
- **请求参数**：
  | 参数名 | 类型 | 位置 | 必填 | 描述 | 默认值 |
  |--------|------|------|------|------|--------|
  | id | int64 | 路径 | 是 | 老师用户ID | - |
  | page | int | 查询 | 否 | 页码 | 1 |
  | pageSize | int | 查询 | 否 | 每页数量 | 10 |

**请求示例**：
```bash
GET /api/v1/teachers/1/students?page=1&pageSize=10
```

**响应信息**：
- **成功响应**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "list": [
        {
          "id": 1,
          "user_id": 2,
          "grade": "高一",
          "school": "第一中学",
          "learning_subjects": ["数学", "英语"],
          "learning_goals": "提高数学成绩",
          "preferred_schedule": ["周一", "周三"],
          "location": "北京市",
          "parent_contact": "13800138000",
          "created_at": "2026-03-03T12:00:00Z",
          "updated_at": "2026-03-03T12:00:00Z"
        }
      ],
      "total": 1,
      "page": 1,
      "size": 10
    }
  }
  ```

- **错误响应**：
  ```json
  {
    "code": 400,
    "message": "无效的老师ID",
    "data": null
  }
  ```

  ```json
  {
    "code": 500,
    "message": "获取失败: 老师用户不存在",
    "data": null
  }
  ```

## 4. 错误码说明

| 状态码 | 消息 | 说明 |
|--------|------|------|
| 400 | 无效的老师ID | 老师ID格式错误 |
| 400 | 无效的学生ID | 学生ID格式错误 |
| 400 | 参数错误 | 请求参数格式错误 |
| 401 | Unauthorized | 未授权访问 |
| 500 | 添加失败: 老师用户不存在 | 老师用户不存在 |
| 500 | 添加失败: 只有老师角色可以添加学生 | 当前用户不是老师角色 |
| 500 | 添加失败: 学生用户不存在 | 学生用户不存在 |
| 500 | 添加失败: 只有学生角色可以被添加 | 要添加的用户不是学生角色 |
| 500 | 移除失败: 老师用户不存在 | 老师用户不存在 |
| 500 | 移除失败: 只有老师角色可以移除学生 | 当前用户不是老师角色 |
| 500 | 更新失败: 老师用户不存在 | 老师用户不存在 |
| 500 | 更新失败: 只有老师角色可以更新关联状态 | 当前用户不是老师角色 |
| 500 | 更新失败: 无效的状态值，只能是active或inactive | 状态值不符合要求 |
| 500 | 获取失败: 老师用户不存在 | 老师用户不存在 |
| 500 | 获取失败: 只有老师角色可以查看关联学生 | 当前用户不是老师角色 |

## 5. 权限说明

- **认证要求**：所有接口都需要通过JWT认证
- **角色要求**：
  - 只有老师角色可以添加、移除学生和更新关联状态
  - 只有老师角色可以查看自己的学生列表
- **访问控制**：老师只能管理自己的学生列表，无法管理其他老师的学生

## 6. 数据模型

### user_service_teacher_student_relations 表

| 字段名 | 类型 | 描述 |
|--------|------|------|
| id | BIGINT | 主键ID |
| teacher_user_id | BIGINT | 老师用户ID |
| student_user_id | BIGINT | 学生用户ID |
| status | VARCHAR(20) | 关联状态（active/inactive） |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

### 索引

| 索引名 | 类型 | 字段 | 说明 |
|--------|------|------|------|
| PRIMARY | 主键 | id | 主键索引 |
| idx_teacher_user_id | 普通 | teacher_user_id | 加速老师相关查询 |
| idx_student_user_id | 普通 | student_user_id | 加速学生相关查询 |
| uk_teacher_student | 唯一 | teacher_user_id, student_user_id | 确保老师和学生的关联关系唯一 |

## 7. 实现细节

1. **数据验证**：
   - 验证老师和学生用户是否存在
   - 验证老师和学生的角色是否正确
   - 验证状态值是否合法

2. **事务处理**：
   - 在添加学生时使用数据库事务确保操作的原子性
   - 确保关联关系的唯一性

3. **性能优化**：
   - 在关联表上创建了索引，提高查询性能
   - 使用JOIN查询获取学生详情

4. **错误处理**：
   - 提供详细的错误信息
   - 统一的错误响应格式

## 8. 示例代码

### 添加学生示例

```bash
# 添加学生到老师
curl -X POST "http://localhost:8080/api/v1/teachers/1/students" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your_jwt_token" \
  -d '{"student_user_id": 2}'
```

### 移除学生示例

```bash
# 从老师移除学生
curl -X DELETE "http://localhost:8080/api/v1/teachers/1/students/2" \
  -H "Authorization: Bearer your_jwt_token"
```

### 更新关联状态示例

```bash
# 更新关联状态为active
curl -X PUT "http://localhost:8080/api/v1/teachers/1/students/2/status" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your_jwt_token" \
  -d '{"status": "active"}'
```

### 获取学生列表示例

```bash
# 获取老师的学生列表
curl -X GET "http://localhost:8080/api/v1/teachers/1/students?page=1&pageSize=10" \
  -H "Authorization: Bearer your_jwt_token"
```

## 9. 注意事项

1. **权限控制**：确保只有老师可以管理自己的学生列表
2. **数据一致性**：使用事务确保关联关系的一致性
3. **错误处理**：妥善处理各种错误情况，返回清晰的错误信息
4. **性能考虑**：对于大量学生的老师，注意分页查询的性能
5. **安全性**：防止SQL注入和其他安全问题

## 10. 版本历史

| 版本 | 日期 | 描述 |
|------|------|------|
| 1.0 | 2026-03-03 | 初始版本，实现基本的关联关系管理功能 |