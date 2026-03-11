# 根据老师ID获取学生列表接口文档

## 1. 接口描述

本接口用于根据老师ID获取其关联的学生列表，支持分页查询。

## 2. HTTP接口

### 2.1 请求信息

- **请求方法**：GET
- **请求路径**：`/api/v1/teachers/:id/students`
- **请求参数**：
  | 参数名 | 类型 | 位置 | 必填 | 描述 | 默认值 |
  |--------|------|------|------|------|--------|
  | id | int64 | 路径 | 是 | 老师用户ID | - |
  | page | int | 查询 | 否 | 页码 | 1 |
  | pageSize | int | 查询 | 否 | 每页数量 | 10 |

### 2.2 响应信息

- **成功响应**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "list": [
        {
          "id": 1,
          "user_id": 1,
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

### 2.3 示例请求

```bash
# 获取ID为1的老师的学生列表，第1页，每页10条
GET /api/v1/teachers/1/students?page=1&pageSize=10
```

## 3. gRPC接口

### 3.1 请求信息

- **服务方法**：`UserService.ListStudentsByTeacher`
- **请求消息**：
  ```protobuf
  message ListStudentsByTeacherRequest {
    int64 teacher_user_id = 1; // 老师用户ID
    int32 page = 2;           // 页码
    int32 pageSize = 3;       // 每页数量
  }
  ```

### 3.2 响应信息

- **响应消息**：
  ```protobuf
  message ListStudentsByTeacherResponse {
    int32 code = 1;           // 状态码
    string message = 2;        // 消息
    repeated Student data = 3; // 学生列表
    int64 total = 4;           // 总数
  }

  message Student {
    int64 id = 1;                // 学生ID
    int64 user_id = 2;            // 用户ID
    string grade = 3;             // 年级
    string school = 4;            // 学校
    repeated string learning_subjects = 5;  // 学习科目
    string learning_goals = 6;    // 学习目标
    repeated string preferred_schedule = 7; // 偏好时间
    string location = 8;          // 位置
    string parent_contact = 9;     // 家长联系方式
    int64 created_at = 10;        // 创建时间（时间戳）
    int64 updated_at = 11;        // 更新时间（时间戳）
  }
  ```

### 3.3 示例请求

```grpc
// gRPC客户端调用示例
request := &user.ListStudentsByTeacherRequest{
    TeacherUserId: 1,
    Page:          1,
    PageSize:      10,
}
response, err := client.ListStudentsByTeacher(context.Background(), request)
```

## 4. 错误码说明

| 状态码 | 消息 | 说明 |
|--------|------|------|
| 400 | 无效的老师ID | 老师ID格式错误 |
| 401 | Unauthorized | 未授权访问 |
| 500 | 获取失败: 老师用户不存在 | 老师用户不存在 |
| 500 | 获取失败: 只有老师角色可以查看关联学生 | 当前用户不是老师角色 |
| 500 | 获取失败: 数据库查询错误 | 数据库查询异常 |

## 5. 权限说明

- **认证要求**：需要通过JWT认证
- **角色要求**：任意角色均可访问，但只有老师角色可以查看自己的学生列表
- **访问控制**：老师只能查看自己的学生列表，无法查看其他老师的学生

## 6. 实现细节

1. **数据存储**：使用 `user_service_teacher_student_relations` 表存储老师和学生的关联关系
2. **查询逻辑**：通过JOIN查询关联表和学生资料表，筛选状态为active的关联记录
3. **分页处理**：支持标准的分页查询，默认每页10条记录
4. **性能优化**：在关联表上创建了索引，提高查询性能

## 7. 相关数据表

### user_service_teacher_student_relations

| 字段名 | 类型 | 描述 |
|--------|------|------|
| id | BIGINT | 主键ID |
| teacher_user_id | BIGINT | 老师用户ID |
| student_user_id | BIGINT | 学生用户ID |
| status | VARCHAR(20) | 状态（active/inactive） |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

### user_service_student_profiles

| 字段名 | 类型 | 描述 |
|--------|------|------|
| id | BIGINT | 主键ID |
| user_id | BIGINT | 用户ID |
| grade | VARCHAR(20) | 年级 |
| school | VARCHAR(100) | 学校 |
| learning_subjects | JSON | 学习科目 |
| learning_goals | TEXT | 学习目标 |
| preferred_schedule | JSON | 偏好时间 |
| location | VARCHAR(100) | 位置 |
| parent_contact | VARCHAR(20) | 家长联系方式 |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |